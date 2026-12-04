package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"github.com/go-chi/chi/v5"
	"io"
	"net/http"
	"time"
	"uwuto/backend/internal/domain"
	"uwuto/backend/internal/service"
)

func (a *API) upload(w http.ResponseWriter, r *http.Request) {
	if a.service.Objects == nil {
		failure(w, domain.ErrUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		failure(w, service.Invalid("не удалось прочитать файл (максимум 5 МБ)"))
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	f, _, err := r.FormFile("file")
	if err != nil {
		failure(w, service.Invalid("добавьте файл в поле file"))
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (5<<20)+1))
	if err != nil || len(data) == 0 || len(data) > 5<<20 {
		failure(w, service.Invalid("фото должно быть не больше 5 МБ"))
		return
	}
	contentType := http.DetectContentType(data)
	ext := ""
	switch contentType {
	case "image/jpeg":
		ext = "jpg"
	case "image/png":
		ext = "png"
	case "image/webp":
		ext = "webp"
	default:
		failure(w, service.Invalid("поддерживаются JPEG, PNG и WebP"))
		return
	}
	random := make([]byte, 16)
	if _, err = rand.Read(random); err != nil {
		failure(w, err)
		return
	}
	key := fmt.Sprintf("%d/%s.%s", current(r).ID, hex.EncodeToString(random), ext)
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	if err = a.service.Objects.Put(ctx, key, bytes.NewReader(data), int64(len(data)), contentType); err != nil {
		failure(w, err)
		return
	}
	u := domain.Upload{Key: key, URL: "/api/media/" + key, OwnerID: current(r).ID, ContentType: contentType, Size: int64(len(data))}
	if err = a.service.SaveUpload(ctx, u); err != nil {
		failure(w, err)
		return
	}
	respond(w, 201, u)
}
func (a *API) media(w http.ResponseWriter, r *http.Request) {
	if a.service.Objects == nil {
		failure(w, domain.ErrUnavailable)
		return
	}
	key := chi.URLParam(r, "*")
	u, err := a.service.Upload(r.Context(), key, current(r).ID)
	if err != nil {
		failure(w, err)
		return
	}
	if a.config.RequireStudentVerification && !current(r).Verified && u.OwnerID != current(r).ID {
		failure(w, domain.ErrForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	reader, _, err := a.service.Objects.Get(ctx, key)
	if err != nil {
		failure(w, err)
		return
	}
	defer reader.Close()
	w.Header().Set("Content-Type", u.ContentType)
	w.Header().Set("Content-Length", fmt.Sprint(u.Size))
	w.Header().Set("Cache-Control", "private, max-age=300")
	io.Copy(w, reader)
}
