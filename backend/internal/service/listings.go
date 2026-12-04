package service

import (
	"context"
	"strings"
	"unicode/utf8"
	"uwuto/backend/internal/domain"
)

type ListingRepository interface {
	Listings(context.Context, domain.User, domain.ListingFilter) (domain.ListingPage, error)
	Listing(context.Context, int64, int64) (domain.Listing, error)
	SaveListing(context.Context, int64, int64, domain.ListingInput) (domain.Listing, error)
	CloseListing(context.Context, int64, int64) error
	Favorite(context.Context, int64, int64, bool) error
	SaveUpload(context.Context, domain.Upload) error
	Upload(context.Context, string, int64) (domain.Upload, error)
	Reviews(context.Context, int64) ([]domain.Review, error)
}

func (s *Service) Listings(ctx context.Context, u domain.User, f domain.ListingFilter) (domain.ListingPage, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 {
		f.PageSize = 24
	}
	if f.PageSize > 100 {
		f.PageSize = 100
	}
	if f.Sort != "" && f.Sort != "newest" && f.Sort != "price_asc" && f.Sort != "price_desc" {
		return domain.ListingPage{}, Invalid("неизвестная сортировка")
	}
	if f.Kind != "" && f.Kind != "offer" && f.Kind != "request" {
		return domain.ListingPage{}, Invalid("неизвестный тип объявления")
	}
	if f.PriceMode != "" && f.PriceMode != "free" && f.PriceMode != "fixed" && f.PriceMode != "negotiable" {
		return domain.ListingPage{}, Invalid("неизвестный тип цены")
	}
	if len(f.Q) > 200 || len(f.Campus) > 200 {
		return domain.ListingPage{}, Invalid("поисковый запрос слишком длинный")
	}
	return s.repo.Listings(ctx, u, f)
}
func (s *Service) SaveListing(ctx context.Context, authorID, id int64, in domain.ListingInput) (domain.Listing, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.Campus = strings.TrimSpace(in.Campus)
	if in.Status == "" {
		in.Status = "active"
	}
	if in.Kind != "offer" && in.Kind != "request" {
		return domain.Listing{}, Invalid("тип объявления: offer или request")
	}
	if utf8.RuneCountInString(in.Title) < 5 || utf8.RuneCountInString(in.Title) > 100 || utf8.RuneCountInString(in.Description) < 10 || utf8.RuneCountInString(in.Description) > 5000 || utf8.RuneCountInString(in.Campus) > 100 || in.CategoryID < 1 || len(in.Photos) > 6 {
		return domain.Listing{}, Invalid("проверьте заголовок, описание, категорию и фото (до 6)")
	}
	if in.PriceMode != "free" && in.PriceMode != "fixed" && in.PriceMode != "negotiable" {
		return domain.Listing{}, Invalid("неизвестный тип цены")
	}
	if in.PriceMinor < 0 || in.PriceMinor > 1000000000 {
		return domain.Listing{}, Invalid("цена вне допустимого диапазона")
	}
	if in.PriceMode != "fixed" {
		in.PriceMinor = 0
	}
	if in.Status != "active" && in.Status != "closed" {
		return domain.Listing{}, Invalid("неизвестный статус")
	}
	return s.repo.SaveListing(ctx, authorID, id, in)
}
