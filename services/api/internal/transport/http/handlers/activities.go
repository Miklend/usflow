package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type createActivityReq struct {
	ActivityGroupID *string  `json:"activity_group_id"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	RoomIDs         []string `json:"room_ids"`
}

func (h *Handlers) CreateActivity(w http.ResponseWriter, r *http.Request) {
	var req createActivityReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	a, err := h.uc.Activities.Create(r.Context(), mustUserID(r), req.ActivityGroupID, req.Title, req.Description, req.RoomIDs)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *Handlers) ListActivities(w http.ResponseWriter, r *http.Request) {
	items, err := h.uc.Activities.List(r.Context(), mustUserID(r))
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handlers) GetActivity(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "activity_id")
	a, err := h.uc.Activities.Get(r.Context(), mustUserID(r), id)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

type updateActivityReq struct {
	ActivityGroupID *string `json:"activity_group_id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
}

func (h *Handlers) UpdateActivity(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "activity_id")
	var req updateActivityReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	a, err := h.uc.Activities.Update(r.Context(), mustUserID(r), id, req.ActivityGroupID, req.Title, req.Description)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *Handlers) DeleteActivity(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "activity_id")
	if err := h.uc.Activities.Delete(r.Context(), mustUserID(r), id); err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

type replaceVisibilityReq struct {
	RoomIDs []string `json:"room_ids"`
}

func (h *Handlers) ReplaceActivityVisibility(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "activity_id")
	var req replaceVisibilityReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	if err := h.uc.Activities.ReplaceVisibility(r.Context(), mustUserID(r), id, req.RoomIDs); err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (h *Handlers) ListRoomActivities(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	items, err := h.uc.Rooms.Activities(r.Context(), mustUserID(r), roomID)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

