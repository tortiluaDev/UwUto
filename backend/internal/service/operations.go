package service

import (
	"context"
	"uwuto/backend/internal/domain"
)

// Simple read operations intentionally stay small; policy-bearing operations live
// in auth, listings and chat services rather than HTTP or SQL adapters.
func (s *Service) Meta(ctx context.Context) (domain.Meta, error) { return s.repo.Meta(ctx) }
func (s *Service) User(ctx context.Context, id int64) (domain.User, error) {
	return s.repo.User(ctx, id)
}
func (s *Service) Listing(ctx context.Context, id, userID int64) (domain.Listing, error) {
	return s.repo.Listing(ctx, id, userID)
}
func (s *Service) CloseListing(ctx context.Context, userID, id int64) error {
	return s.repo.CloseListing(ctx, userID, id)
}
func (s *Service) Favorite(ctx context.Context, userID, id int64, enabled bool) error {
	return s.repo.Favorite(ctx, userID, id, enabled)
}
func (s *Service) SaveUpload(ctx context.Context, u domain.Upload) error {
	return s.repo.SaveUpload(ctx, u)
}
func (s *Service) Upload(ctx context.Context, key string, userID int64) (domain.Upload, error) {
	return s.repo.Upload(ctx, key, userID)
}
func (s *Service) Reviews(ctx context.Context, id int64) ([]domain.Review, error) {
	return s.repo.Reviews(ctx, id)
}
func (s *Service) Conversations(ctx context.Context, id int64) ([]domain.Conversation, error) {
	return s.repo.Conversations(ctx, id)
}
func (s *Service) CreateConversation(ctx context.Context, userID, listingID int64) (domain.Conversation, error) {
	return s.repo.CreateConversation(ctx, userID, listingID)
}
func (s *Service) Messages(ctx context.Context, userID, conversationID int64) ([]domain.Message, error) {
	return s.repo.Messages(ctx, userID, conversationID)
}
func (s *Service) RequestVerification(ctx context.Context, userID int64) (domain.Verification, error) {
	if err := s.repo.RequestVerification(ctx, userID); err != nil {
		return domain.Verification{}, err
	}
	items, err := s.repo.Verifications(ctx)
	if err != nil {
		return domain.Verification{}, err
	}
	for _, v := range items {
		if v.UserID == userID {
			return v, nil
		}
	}
	return domain.Verification{}, domain.ErrNotFound
}
func (s *Service) Verifications(ctx context.Context) ([]domain.Verification, error) {
	return s.repo.Verifications(ctx)
}
func (s *Service) DecideVerification(ctx context.Context, id, adminID int64, approve bool, reason string) (domain.User, error) {
	items, err := s.repo.Verifications(ctx)
	if err != nil {
		return domain.User{}, err
	}
	var userID int64
	for _, v := range items {
		if v.ID == id {
			userID = v.UserID
			break
		}
	}
	if userID == 0 {
		return domain.User{}, domain.ErrNotFound
	}
	if err = s.repo.DecideVerification(ctx, id, adminID, approve, reason); err != nil {
		return domain.User{}, err
	}
	return s.repo.User(ctx, userID)
}
