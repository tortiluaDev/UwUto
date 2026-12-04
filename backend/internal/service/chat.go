package service

import (
	"context"
	"strings"
	"unicode/utf8"
	"uwuto/backend/internal/domain"
)

type ChatRepository interface {
	ConversationPeer(context.Context, int64, int64) (int64, error)
	ReadMessagesThrough(context.Context, int64, int64, int64) (domain.ReadReceipt, error)
	Conversations(context.Context, int64) ([]domain.Conversation, error)
	CreateConversation(context.Context, int64, int64) (domain.Conversation, error)
	Messages(context.Context, int64, int64) ([]domain.Message, error)
	SendMessage(context.Context, int64, int64, string) (domain.Message, error)
	CreateReview(context.Context, int64, int64, int, string) (domain.Review, error)
}

func (s *Service) SendMessage(ctx context.Context, userID, conversationID int64, body string) (domain.Message, error) {
	body = strings.TrimSpace(body)
	if utf8.RuneCountInString(body) < 1 || utf8.RuneCountInString(body) > 4000 {
		return domain.Message{}, Invalid("сообщение должно содержать 1–4000 символов")
	}
	return s.repo.SendMessage(ctx, userID, conversationID, body)
}
func (s *Service) CreateReview(ctx context.Context, userID, conversationID int64, rating int, body string) (domain.Review, error) {
	body = strings.TrimSpace(body)
	if rating < 1 || rating > 5 || utf8.RuneCountInString(body) < 1 || utf8.RuneCountInString(body) > 2000 {
		return domain.Review{}, Invalid("оценка 1–5, отзыв 1–2000 символов")
	}
	return s.repo.CreateReview(ctx, userID, conversationID, rating, body)
}

func (s *Service) ConversationPeer(ctx context.Context, userID, conversationID int64) (int64, error) {
	return s.repo.ConversationPeer(ctx, userID, conversationID)
}
func (s *Service) ReadMessagesThrough(ctx context.Context, userID, conversationID, throughID int64) (domain.ReadReceipt, error) {
	if conversationID < 1 || throughID < 1 {
		return domain.ReadReceipt{}, Invalid("неверная граница прочтения")
	}
	return s.repo.ReadMessagesThrough(ctx, userID, conversationID, throughID)
}
