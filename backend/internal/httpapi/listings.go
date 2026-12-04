package httpapi

import (
	"net/http"
	"strconv"
	"uwuto/backend/internal/domain"
	"uwuto/backend/internal/service"
)

func (a *API) listings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := domain.ListingFilter{Q: q.Get("q"), Kind: q.Get("kind"), PriceMode: q.Get("price_mode"), Campus: q.Get("campus"), Sort: q.Get("sort"), Page: 1, PageSize: 24}
	for _, v := range []struct {
		name string
		to   *int64
	}{{"category_id", &f.CategoryID}, {"faculty_id", &f.FacultyID}, {"author_id", &f.AuthorID}} {
		if q.Get(v.name) != "" {
			n, err := strconv.ParseInt(q.Get(v.name), 10, 64)
			if err != nil || n < 1 {
				failure(w, service.Invalid("неверный фильтр "+v.name))
				return
			}
			*v.to = n
		}
	}
	if q.Get("mine") == "true" {
		f.AuthorID = current(r).ID
	}
	for _, v := range []struct {
		name string
		to   *int
	}{{"page", &f.Page}, {"page_size", &f.PageSize}} {
		if q.Get(v.name) != "" {
			n, err := strconv.Atoi(q.Get(v.name))
			if err != nil || n < 1 || n > 100000 {
				failure(w, service.Invalid("неверная пагинация"))
				return
			}
			*v.to = n
		}
	}
	for _, name := range []string{"min_price", "max_price"} {
		if q.Get(name) != "" {
			n, err := strconv.ParseInt(q.Get(name), 10, 64)
			if err != nil || n < 0 {
				failure(w, service.Invalid("неверная цена"))
				return
			}
			if name == "min_price" {
				f.MinPrice = &n
			} else {
				f.MaxPrice = &n
			}
		}
	}
	p, err := a.service.Listings(r.Context(), current(r), f)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, p)
}
func (a *API) listing(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		failure(w, err)
		return
	}
	l, err := a.service.Listing(r.Context(), id, current(r).ID)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, l)
}
func (a *API) saveListing(w http.ResponseWriter, r *http.Request) {
	var in domain.ListingInput
	var id int64
	var err error
	if r.Method == "PATCH" {
		id, err = pathID(r)
		if err != nil {
			failure(w, err)
			return
		}
		l, e := a.service.Listing(r.Context(), id, current(r).ID)
		if e != nil {
			failure(w, e)
			return
		}
		if l.AuthorID != current(r).ID {
			failure(w, domain.ErrForbidden)
			return
		}
		in = l.ListingInput
	}
	if err = decode(w, r, &in); err != nil {
		failure(w, err)
		return
	}
	l, err := a.service.SaveListing(r.Context(), current(r).ID, id, in)
	if err != nil {
		failure(w, err)
		return
	}
	status := 201
	if id > 0 {
		status = 200
	}
	respond(w, status, l)
}
func (a *API) closeListing(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err == nil {
		err = a.service.CloseListing(r.Context(), current(r).ID, id)
	}
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 204, nil)
}
func (a *API) favorite(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err == nil {
		err = a.service.Favorite(r.Context(), current(r).ID, id, r.Method == "PUT")
	}
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 204, nil)
}
func (a *API) favorites(w http.ResponseWriter, r *http.Request) {
	p, err := a.service.Listings(r.Context(), current(r), domain.ListingFilter{Favorites: true, Page: 1, PageSize: 100})
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, p.Items)
}
func (a *API) recommendations(w http.ResponseWriter, r *http.Request) {
	p, err := a.service.Listings(r.Context(), current(r), domain.ListingFilter{Recommended: true, Page: 1, PageSize: 24})
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, p.Items)
}
func (a *API) user(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		failure(w, err)
		return
	}
	u, err := a.service.User(r.Context(), id)
	if err != nil {
		failure(w, err)
		return
	}
	u.Email = ""
	u.VerificationReason = ""
	a.respondUser(w, 200, u)
}
func (a *API) reviews(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		failure(w, err)
		return
	}
	v, err := a.service.Reviews(r.Context(), id)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, v)
}
