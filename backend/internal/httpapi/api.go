// Package httpapi translates HTTP requests into application operations.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"uwuto/backend/internal/domain"
	"uwuto/backend/internal/service"
)

type Config struct {
	RequireStudentVerification bool
	SecureCookie               bool
	WebDir                     string
}
type API struct {
	service  *service.Service
	config   Config
	mu       sync.Mutex
	attempts map[string]attempt
	router   http.Handler
	chat     *chatHub
}
type attempt struct {
	count int
	since time.Time
}
type userKey struct{}

func current(r *http.Request) domain.User {
	u, _ := r.Context().Value(userKey{}).(domain.User)
	return u
}
func New(s *service.Service, c Config) *API {
	a := &API{service: s, config: c, attempts: map[string]attempt{}, chat: newChatHub()}
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, middleware.RequestID, a.security)
	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/api/meta", a.meta)
	r.Post("/api/auth/register", a.register)
	r.Post("/api/auth/login", a.login)
	r.Post("/api/auth/logout", a.logout)
	r.Group(func(r chi.Router) {
		r.Use(a.auth)
		r.Get("/api/me", a.me)
		r.Patch("/api/me", a.profile)
		r.Post("/api/verifications", a.verification)
		r.Post("/api/uploads", a.upload)
		r.Get("/api/media/*", a.media)
		r.Group(func(r chi.Router) {
			r.Use(a.verified)
			r.Get("/api/chat/ws", a.chatSocket)
			r.Get("/api/listings", a.listings)
			r.Post("/api/listings", a.saveListing)
			r.Get("/api/listings/{id}", a.listing)
			r.Patch("/api/listings/{id}", a.saveListing)
			r.Delete("/api/listings/{id}", a.closeListing)
			r.Put("/api/listings/{id}/favorite", a.favorite)
			r.Delete("/api/listings/{id}/favorite", a.favorite)
			r.Get("/api/conversations", a.conversations)
			r.Post("/api/conversations", a.createConversation)
			r.Get("/api/conversations/{id}/messages", a.messages)
			r.Post("/api/conversations/{id}/messages", a.sendMessage)
			r.Post("/api/conversations/{id}/reviews", a.createReview)
			r.Get("/api/favorites", a.favorites)
			r.Get("/api/recommendations", a.recommendations)
			r.Get("/api/users/{id}", a.user)
			r.Get("/api/users/{id}/reviews", a.reviews)
		})
		r.Group(func(r chi.Router) {
			r.Use(a.admin)
			r.Get("/api/admin/verifications", a.verifications)
			r.Post("/api/admin/verifications/{id}", a.decide)
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || a.config.WebDir == "" {
			failure(w, domain.ErrNotFound)
			return
		}
		file := filepath.Join(a.config.WebDir, strings.TrimPrefix(filepath.Clean("/"+r.URL.Path), "/"))
		if info, err := os.Stat(file); err != nil || info.IsDir() {
			file = filepath.Join(a.config.WebDir, "index.html")
		}
		if _, err := os.Stat(file); err != nil {
			failure(w, domain.ErrNotFound)
			return
		}
		http.ServeFile(w, r, file)
	})
	a.router = r
	return a
}
func (a *API) security(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != "GET" && r.Method != "HEAD" && r.Method != "OPTIONS" {
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				respond(w, 403, map[string]string{"error": "запрос с другого сайта запрещён"})
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Host != r.Host || (u.Scheme != "http" && u.Scheme != "https") {
					respond(w, 403, map[string]string{"error": "запрос с другого сайта запрещён"})
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}
func (a *API) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("uwuto_session")
		if err != nil {
			failure(w, domain.ErrUnauthorized)
			return
		}
		u, err := a.service.Authenticate(r.Context(), c.Value)
		if err != nil {
			failure(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
	})
}
func (a *API) verified(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.config.RequireStudentVerification && !current(r).Verified {
			failure(w, fmtForbidden("дождитесь очной проверки студенческого"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (a *API) admin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if current(r).Role != "admin" {
			failure(w, domain.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func fmtForbidden(s string) error { return &forbiddenError{s} }

type forbiddenError struct{ message string }

func (e *forbiddenError) Error() string { return e.message }
func (e *forbiddenError) Unwrap() error { return domain.ErrForbidden }
func decode(w http.ResponseWriter, r *http.Request, to any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(to); err != nil {
		return service.Invalid("некорректный JSON")
	}
	if err := d.Decode(&struct{}{}); err != io.EOF {
		return service.Invalid("ожидается один JSON объект")
	}
	return nil
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if status != 204 {
		json.NewEncoder(w).Encode(v)
	}
}
func failure(w http.ResponseWriter, err error) {
	status := 500
	switch {
	case errors.Is(err, domain.ErrUnavailable):
		status = 503
	case errors.Is(err, domain.ErrInvalid):
		status = 400
	case errors.Is(err, domain.ErrUnauthorized):
		status = 401
	case errors.Is(err, domain.ErrForbidden):
		status = 403
	case errors.Is(err, domain.ErrNotFound):
		status = 404
	case errors.Is(err, domain.ErrConflict):
		status = 409
	}
	message := err.Error()
	if status == 503 {
		log.Printf("photo service unavailable: %v", err)
		message = domain.ErrUnavailable.Error()
	}
	if status == 500 {
		log.Printf("request failed: %v", err)
		message = "Не удалось выполнить запрос. Попробуйте ещё раз."
	}
	respond(w, status, map[string]string{"error": message})
}
func (a *API) setCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{Name: "uwuto_session", Value: token, Path: "/", HttpOnly: true, Secure: a.config.SecureCookie, SameSite: http.SameSiteLaxMode, MaxAge: 14 * 24 * 60 * 60})
}
func (a *API) rateLimited(r *http.Request) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx >= 0 {
		ip = ip[:idx]
	}
	now := time.Now()
	for k, v := range a.attempts {
		if now.Sub(v.since) > time.Minute {
			delete(a.attempts, k)
		}
	}
	v := a.attempts[ip]
	if v.since.IsZero() {
		v.since = now
	}
	v.count++
	a.attempts[ip] = v
	return v.count > 30
}
func (a *API) meta(w http.ResponseWriter, r *http.Request) {
	m, err := a.service.Meta(r.Context())
	if err != nil {
		failure(w, err)
		return
	}
	m.VerificationRequired = a.config.RequireStudentVerification
	respond(w, 200, m)
}
func (a *API) register(w http.ResponseWriter, r *http.Request) {
	if a.rateLimited(r) {
		respond(w, 429, map[string]string{"error": "Слишком много попыток. Подождите минуту."})
		return
	}
	var in domain.RegisterInput
	if err := decode(w, r, &in); err != nil {
		failure(w, err)
		return
	}
	u, token, err := a.service.Register(r.Context(), in)
	if err != nil {
		failure(w, err)
		return
	}
	a.setCookie(w, token)
	a.respondUser(w, 201, u)
}
func (a *API) login(w http.ResponseWriter, r *http.Request) {
	if a.rateLimited(r) {
		respond(w, 429, map[string]string{"error": "Слишком много попыток. Подождите минуту."})
		return
	}
	var in domain.Credentials
	if err := decode(w, r, &in); err != nil {
		failure(w, err)
		return
	}
	u, token, err := a.service.Login(r.Context(), in)
	if err != nil {
		failure(w, err)
		return
	}
	a.setCookie(w, token)
	a.respondUser(w, 200, u)
}
func (a *API) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("uwuto_session"); err == nil {
		if err = a.service.Logout(r.Context(), c.Value); err != nil {
			failure(w, err)
			return
		}
		a.chat.closeSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "uwuto_session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: a.config.SecureCookie, SameSite: http.SameSiteLaxMode})
	respond(w, 204, nil)
}
func (a *API) me(w http.ResponseWriter, r *http.Request) { a.respondUser(w, 200, current(r)) }
func (a *API) profile(w http.ResponseWriter, r *http.Request) {
	u0 := current(r)
	in := domain.ProfileInput{Name: u0.Name, FacultyID: u0.FacultyID, StudentGroup: u0.StudentGroup, Bio: u0.Bio, Campus: u0.Campus, AvatarKey: u0.AvatarKey, Interests: u0.Interests}
	if err := decode(w, r, &in); err != nil {
		failure(w, err)
		return
	}
	u, err := a.service.UpdateProfile(r.Context(), current(r).ID, in)
	if err != nil {
		failure(w, err)
		return
	}
	if a.config.RequireStudentVerification && !u.Verified {
		a.chat.closeUser(u.ID)
	}
	a.respondUser(w, 200, u)
}
func (a *API) verification(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.RequestVerification(r.Context(), current(r).ID)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 201, v)
}
func (a *API) verifications(w http.ResponseWriter, r *http.Request) {
	v, err := a.service.Verifications(r.Context())
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, v)
}
func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		return 0, service.Invalid("неверный идентификатор")
	}
	return id, nil
}
func (a *API) decide(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		failure(w, err)
		return
	}
	var in struct {
		Approve bool   `json:"approve"`
		Reason  string `json:"reason"`
	}
	if err = decode(w, r, &in); err != nil {
		failure(w, err)
		return
	}
	if len(in.Reason) > 1000 {
		failure(w, service.Invalid("причина слишком длинная"))
		return
	}
	u, err := a.service.DecideVerification(r.Context(), id, current(r).ID, in.Approve, in.Reason)
	if err != nil {
		failure(w, err)
		return
	}
	if a.config.RequireStudentVerification && !u.Verified {
		a.chat.closeUser(u.ID)
	}
	a.respondUser(w, 200, u)
}

func (a *API) respondUser(w http.ResponseWriter, status int, u domain.User) {
	u.VerificationRequired = a.config.RequireStudentVerification
	respond(w, status, u)
}
