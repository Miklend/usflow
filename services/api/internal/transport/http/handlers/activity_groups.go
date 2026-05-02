package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type createActivityGroupReq struct {
	Title string `json:"title"`
}

func (h *Handlers) CreateActivityGroup(w http.ResponseWriter, r *http.Request) {
	var req createActivityGroupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	g, err := h.uc.ActivityGroups.Create(r.Context(), mustUserID(r), req.Title)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (h *Handlers) ListActivityGroups(w http.ResponseWriter, r *http.Request) {
	items, err := h.uc.ActivityGroups.List(r.Context(), mustUserID(r))
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handlers) GetActivityGroup(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "activity_group_id")
	g, err := h.uc.ActivityGroups.Get(r.Context(), mustUserID(r), id)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

type updateActivityGroupReq struct {
	Title string `json:"title"`
}

func (h *Handlers) UpdateActivityGroup(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "activity_group_id")
	var req updateActivityGroupReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	g, err := h.uc.ActivityGroups.Update(r.Context(), mustUserID(r), id, req.Title)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (h *Handlers) DeleteActivityGroup(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "activity_group_id")
	if err := h.uc.ActivityGroups.Delete(r.Context(), mustUserID(r), id); err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

