package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/coder/websocket"
	"log"
	"net/http"
	"sync"
	"time"
	"unicode/utf8"
	"uwuto/backend/internal/domain"
)

const chatQueueSize = 64

// chatHub owns only live transports. SQLite remains the source of truth and
// reconnecting clients restore history via the HTTP API.
type chatHub struct {
	mu     sync.Mutex
	users  map[int64]map[*chatClient]struct{}
	closed bool
	wg     sync.WaitGroup
}
type chatClient struct {
	conn   *websocket.Conn
	userID int64
	token  string
	queue  chan chatEvent
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
}
type chatEvent struct {
	Type           string          `json:"type"`
	RequestID      string          `json:"request_id,omitempty"`
	Code           string          `json:"code,omitempty"`
	Error          string          `json:"error,omitempty"`
	Message        *domain.Message `json:"message,omitempty"`
	ConversationID int64           `json:"conversation_id,omitempty"`
	ReaderID       int64           `json:"reader_id,omitempty"`
	ThroughID      int64           `json:"through_id,omitempty"`
	ReadAt         string          `json:"read_at,omitempty"`
}

func newChatHub() *chatHub  { return &chatHub{users: map[int64]map[*chatClient]struct{}{}} }
func (c *chatClient) stop() { c.once.Do(func() { c.cancel(); c.conn.CloseNow() }) }
func (c *chatClient) enqueue(v chatEvent) {
	select {
	case <-c.ctx.Done():
		return
	default:
	}
	select {
	case c.queue <- v:
	default:
		c.stop()
	}
}
func (h *chatHub) add(c *chatClient) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	if h.users[c.userID] == nil {
		h.users[c.userID] = map[*chatClient]struct{}{}
	}
	h.users[c.userID][c] = struct{}{}
	h.wg.Add(1)
	return true
}
func (h *chatHub) remove(c *chatClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.users[c.userID], c)
	h.wg.Done()
	if len(h.users[c.userID]) == 0 {
		delete(h.users, c.userID)
	}
}
func (h *chatHub) publish(userIDs []int64, v chatEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range userIDs {
		for c := range h.users[id] {
			c.enqueue(v)
		}
	}
}
func (h *chatHub) closeSession(token string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, tabs := range h.users {
		for c := range tabs {
			if c.token == token {
				c.stop()
			}
		}
	}
}
func (h *chatHub) closeUser(id int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.users[id] {
		c.stop()
	}
}
func (h *chatHub) close() {
	h.mu.Lock()
	h.closed = true
	for _, tabs := range h.users {
		for c := range tabs {
			c.stop()
		}
	}
	h.mu.Unlock()
	h.wg.Wait()
}

// Close releases hijacked WebSocket connections; http.Server.Shutdown does not.
func (a *API) Close()                                           { a.chat.close() }
func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) { a.router.ServeHTTP(w, r) }
func (a *API) chatSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	conn.SetReadLimit(20 << 10)
	cookie, _ := r.Cookie("uwuto_session")
	ctx, cancel := context.WithCancel(r.Context())
	client := &chatClient{conn: conn, userID: current(r).ID, token: cookie.Value, ctx: ctx, cancel: cancel, queue: make(chan chatEvent, chatQueueSize)}
	if !a.chat.add(client) {
		client.stop()
		return
	}
	defer a.chat.remove(client)
	defer client.stop()
	client.enqueue(chatEvent{Type: "ready"})
	done := make(chan struct{})
	go func() { defer close(done); a.chatWriter(client) }()
	for {
		kind, payload, err := conn.Read(ctx)
		if err != nil {
			break
		}
		if kind != websocket.MessageText {
			client.enqueue(chatEvent{Type: "error", Code: "invalid", Error: "Ожидается текстовый JSON"})
			continue
		}
		if !a.chatSessionValid(client) {
			break
		}
		a.chatCommand(client, payload)
	}
	client.stop()
	<-done
}
func (a *API) chatSessionValid(c *chatClient) bool {
	ctx, cancel := context.WithTimeout(c.ctx, 3*time.Second)
	defer cancel()
	u, err := a.service.Authenticate(ctx, c.token)
	if err != nil || u.ID != c.userID || (a.config.RequireStudentVerification && !u.Verified) {
		c.stop()
		return false
	}
	return true
}
func (a *API) chatWriter(c *chatClient) {
	defer c.stop()
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case event := <-c.queue:
			if !a.chatSessionValid(c) {
				return
			}
			data, err := json.Marshal(event)
			if err != nil {
				return
			}
			ctx, cancel := context.WithTimeout(c.ctx, 5*time.Second)
			err = c.conn.Write(ctx, websocket.MessageText, data)
			cancel()
			if err != nil {
				return
			}
		case <-ticker.C:
			if !a.chatSessionValid(c) {
				return
			}
			ctx, cancel := context.WithTimeout(c.ctx, 5*time.Second)
			err := c.conn.Ping(ctx)
			cancel()
			if err != nil {
				return
			}
		}
	}
}

type chatCommand struct {
	Type           string `json:"type"`
	RequestID      string `json:"request_id"`
	ConversationID int64  `json:"conversation_id"`
	Body           string `json:"body"`
	ThroughID      int64  `json:"through_id"`
}

func (a *API) chatCommand(c *chatClient, payload []byte) {
	var command chatCommand
	if err := json.Unmarshal(payload, &command); err != nil {
		c.enqueue(chatEvent{Type: "error", Code: "invalid", Error: "Некорректная команда JSON"})
		return
	}
	if command.RequestID == "" || utf8.RuneCountInString(command.RequestID) > 100 || command.ConversationID < 1 {
		c.enqueue(chatEvent{Type: "error", RequestID: command.RequestID, Code: "invalid", Error: "Нужны request_id и conversation_id"})
		return
	}
	ctx, cancel := context.WithTimeout(c.ctx, 5*time.Second)
	defer cancel()
	peer, err := a.service.ConversationPeer(ctx, c.userID, command.ConversationID)
	if err != nil {
		c.enqueue(chatFailure(command.RequestID, err))
		return
	}
	users := []int64{c.userID, peer}
	switch command.Type {
	case "message.send":
		message, err := a.service.SendMessage(ctx, c.userID, command.ConversationID, command.Body)
		if err != nil {
			c.enqueue(chatFailure(command.RequestID, err))
			return
		}
		c.enqueue(chatEvent{Type: "ack", RequestID: command.RequestID, Message: &message})
		a.chat.publish(users, chatEvent{Type: "message.created", Message: &message})
		a.chat.publish(users, chatEvent{Type: "conversations.changed"})
	case "messages.read":
		receipt, err := a.service.ReadMessagesThrough(ctx, c.userID, command.ConversationID, command.ThroughID)
		if err != nil {
			c.enqueue(chatFailure(command.RequestID, err))
			return
		}
		c.enqueue(chatEvent{Type: "ack", RequestID: command.RequestID})
		a.chat.publish(users, chatEvent{Type: "messages.read", ConversationID: receipt.ConversationID, ReaderID: receipt.ReaderID, ThroughID: receipt.ThroughID, ReadAt: receipt.ReadAt})
		a.chat.publish(users, chatEvent{Type: "conversations.changed"})
	default:
		c.enqueue(chatEvent{Type: "error", RequestID: command.RequestID, Code: "invalid", Error: "Неизвестная команда"})
	}
}
func chatFailure(requestID string, err error) chatEvent {
	code := "internal"
	message := "Не удалось выполнить команду. Попробуйте ещё раз."
	switch {
	case errors.Is(err, domain.ErrForbidden):
		code = "forbidden"
		message = err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		code = "unauthorized"
		message = err.Error()
	case errors.Is(err, domain.ErrInvalid):
		code = "invalid"
		message = err.Error()
	case errors.Is(err, domain.ErrNotFound):
		code = "not_found"
		message = err.Error()
	default:
		log.Printf("chat command failed: %v", err)
	}
	return chatEvent{Type: "error", RequestID: requestID, Code: code, Error: message}
}
func (a *API) publishConversationChanged(ctx context.Context, userID, conversationID int64) {
	peer, err := a.service.ConversationPeer(ctx, userID, conversationID)
	if err != nil {
		log.Printf("chat event recipients: %v", err)
		return
	}
	a.chat.publish([]int64{userID, peer}, chatEvent{Type: "conversations.changed"})
}
func (a *API) publishMessage(ctx context.Context, userID int64, message domain.Message) {
	peer, err := a.service.ConversationPeer(ctx, userID, message.ConversationID)
	if err != nil {
		log.Printf("chat event recipients: %v", err)
		return
	}
	users := []int64{userID, peer}
	a.chat.publish(users, chatEvent{Type: "message.created", Message: &message})
	a.chat.publish(users, chatEvent{Type: "conversations.changed"})
}
