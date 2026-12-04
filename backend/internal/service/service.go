// Package service owns application rules. Repository interfaces belong to this
// consumer; SQLite and object storage remain replaceable adapters.
package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"io"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
	"uwuto/backend/internal/domain"
)

type Repository interface {
	ListingRepository
	ChatRepository
	Meta(context.Context) (domain.Meta, error)
	CreateUser(context.Context, domain.RegisterInput, string) (domain.User, error)
	Password(context.Context, string) (int64, string, error)
	User(context.Context, int64) (domain.User, error)
	Session(context.Context, string) (domain.User, error)
	SaveSession(context.Context, string, int64, string) error
	DeleteSession(context.Context, string) error
	UpdateProfile(context.Context, int64, domain.ProfileInput) (domain.User, error)
	RequestVerification(context.Context, int64) error
	Verifications(context.Context) ([]domain.Verification, error)
	DecideVerification(context.Context, int64, int64, bool, string) error
	BootstrapAdmin(context.Context, string, string, string) error
}
type Objects interface {
	Put(context.Context, string, io.Reader, int64, string) error
	Get(context.Context, string) (io.ReadCloser, string, error)
}
type Service struct {
	repo    Repository
	Objects Objects
}

func New(repo Repository, objects Objects) *Service { return &Service{repo: repo, Objects: objects} }
func Invalid(message string) error                  { return fmt.Errorf("%w: %s", domain.ErrInvalid, message) }
func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
func (s *Service) Register(ctx context.Context, in domain.RegisterInput) (domain.User, string, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	in.StudentGroup = strings.TrimSpace(in.StudentGroup)
	if _, err := mail.ParseAddress(in.Email); err != nil || len(in.Email) > 254 || strings.ContainsAny(in.Email, " <>\r\n") {
		return domain.User{}, "", Invalid("нужен корректный email")
	}
	if utf8.RuneCountInString(in.Name) < 2 || utf8.RuneCountInString(in.Name) > 80 || in.FacultyID < 1 || len(in.StudentGroup) > 40 {
		return domain.User{}, "", Invalid("проверьте имя, факультет и группу")
	}
	if len(in.Password) < 10 || len(in.Password) > 72 {
		return domain.User{}, "", Invalid("пароль должен содержать от 10 до 72 байт")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, "", err
	}
	u, err := s.repo.CreateUser(ctx, in, string(hash))
	if err != nil {
		return domain.User{}, "", err
	}
	token, err := s.newSession(ctx, u.ID)
	return u, token, err
}
func (s *Service) Login(ctx context.Context, in domain.Credentials) (domain.User, string, error) {
	id, hash, err := s.repo.Password(ctx, strings.ToLower(strings.TrimSpace(in.Email)))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		return domain.User{}, "", fmt.Errorf("%w: неверный email или пароль", domain.ErrUnauthorized)
	}
	u, err := s.repo.User(ctx, id)
	if err != nil {
		return u, "", err
	}
	token, err := s.newSession(ctx, id)
	return u, token, err
}
func (s *Service) newSession(ctx context.Context, id int64) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	t := hex.EncodeToString(b)
	return t, s.repo.SaveSession(ctx, hashToken(t), id, time.Now().UTC().Add(14*24*time.Hour).Format(time.RFC3339Nano))
}
func (s *Service) Authenticate(ctx context.Context, token string) (domain.User, error) {
	if len(token) != 64 {
		return domain.User{}, domain.ErrUnauthorized
	}
	return s.repo.Session(ctx, hashToken(token))
}
func (s *Service) Logout(ctx context.Context, token string) error {
	return s.repo.DeleteSession(ctx, hashToken(token))
}
func (s *Service) BootstrapAdmin(ctx context.Context, email, password, name string) error {
	if len(password) < 10 || len(password) > 72 {
		return Invalid("пароль администратора 10–72 байта")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.BootstrapAdmin(ctx, strings.ToLower(strings.TrimSpace(email)), string(h), name)
}
func (s *Service) UpdateProfile(ctx context.Context, id int64, in domain.ProfileInput) (domain.User, error) {
	in.Name = strings.TrimSpace(in.Name)
	if utf8.RuneCountInString(in.Name) < 2 || utf8.RuneCountInString(in.Name) > 80 || in.FacultyID < 1 || len(in.StudentGroup) > 40 || utf8.RuneCountInString(in.Bio) > 2000 || utf8.RuneCountInString(in.Campus) > 100 || len(in.Interests) > 7 {
		return domain.User{}, Invalid("проверьте поля профиля")
	}
	return s.repo.UpdateProfile(ctx, id, in)
}
