package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *Handlers) ListRoomMatches(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	items, err := h.uc.Matches.ListByRoom(r.Context(), mustUserID(r), roomID)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handlers) GetMatch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "match_id")
	m, err := h.uc.Matches.Get(r.Context(), mustUserID(r), id)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

