package httpapi

import (
	"net/http"
	"uwuto/backend/internal/service"
)

func (a *API) conversations(w http.ResponseWriter, r *http.Request) {
	items, err := a.service.Conversations(r.Context(), current(r).ID)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, items)
}
func (a *API) createConversation(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ListingID int64 `json:"listing_id"`
	}
	if err := decode(w, r, &in); err != nil {
		failure(w, err)
		return
	}
	if in.ListingID < 1 {
		failure(w, service.Invalid("нужен идентификатор объявления"))
		return
	}
	v, err := a.service.CreateConversation(r.Context(), current(r).ID, in.ListingID)
	if err != nil {
		failure(w, err)
		return
	}
	a.publishConversationChanged(r.Context(), current(r).ID, v.ID)
	respond(w, 201, v)
}
func (a *API) messages(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		failure(w, err)
		return
	}
	items, err := a.service.Messages(r.Context(), current(r).ID, id)
	if err != nil {
		failure(w, err)
		return
	}
	respond(w, 200, items)
}
func (a *API) sendMessage(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		failure(w, err)
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if err = decode(w, r, &in); err != nil {
		failure(w, err)
		return
	}
	v, err := a.service.SendMessage(r.Context(), current(r).ID, id, in.Body)
	if err != nil {
		failure(w, err)
		return
	}
	a.publishMessage(r.Context(), current(r).ID, v)
	respond(w, 201, v)
}
func (a *API) createReview(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		failure(w, err)
		return
	}
	var in struct {
		Rating int    `json:"rating"`
		Body   string `json:"body"`
	}
	if err = decode(w, r, &in); err != nil {
		failure(w, err)
		return
	}
	v, err := a.service.CreateReview(r.Context(), current(r).ID, id, in.Rating, in.Body)
	if err != nil {
		failure(w, err)
		return
	}
	a.publishConversationChanged(r.Context(), current(r).ID, id)
	respond(w, 201, v)
}
