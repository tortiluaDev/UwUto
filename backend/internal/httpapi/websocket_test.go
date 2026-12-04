package httpapi_test

import (
	"context"
	"encoding/json"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"net/http"
	"strings"
	"testing"
	"time"
)

func wsURL(base string) string { return "ws" + strings.TrimPrefix(base, "http") + "/api/chat/ws" }
func TestWebSocketRequiresVerifiedSessionAndSameOrigin(t *testing.T) {
	c, base, svc := setup(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, res, err := websocket.Dial(ctx, wsURL(base), nil)
	if err == nil || res == nil || res.StatusCode != 401 {
		t.Fatalf("anonymous handshake: response=%v err=%v", res, err)
	}
	request(t, c, base, "POST", "/api/auth/register", `{"email":"pending@example.test","password":"safe-password-123","name":"Студент","faculty_id":1}`, 201)
	_, res, err = websocket.Dial(ctx, wsURL(base), &websocket.DialOptions{HTTPClient: c})
	if err == nil || res == nil || res.StatusCode != 403 {
		t.Fatalf("unverified handshake: response=%v err=%v", res, err)
	}
	verified := verifiedClient(t, svc, base, "verified@example.test", "Проверенный")
	_, res, err = websocket.Dial(ctx, wsURL(base), &websocket.DialOptions{HTTPClient: verified, HTTPHeader: http.Header{"Origin": []string{"https://foreign.example"}}})
	if err == nil || res == nil || res.StatusCode != 403 {
		t.Fatalf("cross-site handshake: response=%v err=%v", res, err)
	}
	conn, _, err := websocket.Dial(ctx, wsURL(base), &websocket.DialOptions{HTTPClient: verified})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	var event map[string]any
	if err = wsjson.Read(ctx, conn, &event); err != nil {
		t.Fatal(err)
	}
	if event["type"] != "ready" {
		t.Fatalf("unexpected first event: %+v", event)
	}
}

func socket(t *testing.T, c *http.Client, base string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, wsURL(base), &websocket.DialOptions{HTTPClient: c})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	receive(t, conn, "ready")
	return conn
}
func receive(t *testing.T, c *websocket.Conn, typ string) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	for range 12 {
		var event map[string]any
		if err := wsjson.Read(ctx, c, &event); err != nil {
			t.Fatal(err)
		}
		if event["type"] == typ {
			return event
		}
		if event["type"] == "error" {
			t.Fatalf("unexpected socket error: %+v", event)
		}
	}
	t.Fatalf("event %s not received", typ)
	return nil
}
func send(t *testing.T, c *websocket.Conn, command any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, c, command); err != nil {
		t.Fatal(err)
	}
}
func TestWebSocketPrivateDeliveryReadThroughAndReconnectHistory(t *testing.T) {
	_, base, svc := setup(t)
	a := verifiedClient(t, svc, base, "author@example.test", "Автор")
	b := verifiedClient(t, svc, base, "peer@example.test", "Заказчик")
	outsider := verifiedClient(t, svc, base, "outsider@example.test", "Другой")
	request(t, a, base, "POST", "/api/listings", `{"kind":"offer","title":"Макет сайта для проекта","description":"Сделаю макет сайта для портфолио","category_id":2,"price_mode":"free","photos":[]}`, 201)
	request(t, b, base, "POST", "/api/conversations", `{"listing_id":1}`, 201)
	authorSocket := socket(t, a, base)
	peerSocket := socket(t, b, base)
	foreignSocket := socket(t, outsider, base)
	send(t, foreignSocket, map[string]any{"type": "message.send", "request_id": "foreign", "conversation_id": 1, "body": "Чужое сообщение"})
	denied := receive(t, foreignSocket, "error")
	if denied["code"] != "forbidden" {
		t.Fatalf("privacy: %+v", denied)
	}
	send(t, peerSocket, map[string]any{"type": "message.send", "request_id": "first", "conversation_id": 1, "body": "Встретимся после пар?"})
	ack := receive(t, peerSocket, "ack")
	if ack["request_id"] != "first" {
		t.Fatalf("missing ack: %+v", ack)
	}
	first := receive(t, authorSocket, "message.created")["message"].(map[string]any)
	if first["body"] != "Встретимся после пар?" {
		t.Fatalf("unexpected delivery: %+v", first)
	}
	send(t, peerSocket, map[string]any{"type": "message.send", "request_id": "later", "conversation_id": 1, "body": "Буду у главного корпуса"})
	receive(t, peerSocket, "ack")
	receive(t, authorSocket, "message.created")
	send(t, authorSocket, map[string]any{"type": "messages.read", "request_id": "read", "conversation_id": 1, "through_id": first["id"]})
	receive(t, authorSocket, "ack")
	receipt := receive(t, peerSocket, "messages.read")
	if receipt["through_id"] != first["id"] {
		t.Fatalf("read boundary: %+v", receipt)
	}
	peerSocket.CloseNow()
	socket(t, b, base)
	res, err := b.Get(base + "/api/conversations/1/messages")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var history []map[string]any
	if err = json.NewDecoder(res.Body).Decode(&history); err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 || history[0]["body"] != "Встретимся после пар?" || history[0]["read_at"] == nil || history[1]["read_at"] != nil {
		t.Fatalf("persisted history/read boundary: %+v", history)
	}
	request(t, b, base, "POST", "/api/auth/logout", "{}", 204)
}

func TestDefaultOpenRegistrationAllowsHTTPAndWebSocket(t *testing.T) {
	c, base, _ := setupWithVerification(t, false)
	u := request(t, c, base, "POST", "/api/auth/register", `{"email":"open@example.test","password":"safe-password-123","name":"Новый студент","faculty_id":1}`, 201)
	if u["verified"] != false {
		t.Fatalf("registration must not fake verification: %+v", u)
	}
	request(t, c, base, "GET", "/api/listings", "", 200)
	socket(t, c, base)
}
