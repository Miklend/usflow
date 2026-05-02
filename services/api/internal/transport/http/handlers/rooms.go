package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"usflow/services/api/internal/domain"
)

type createRoomReq struct {
	Title string         `json:"title"`
	Type  domain.RoomType `json:"type"`
}

func (h *Handlers) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req createRoomReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	room, err := h.uc.Rooms.Create(r.Context(), mustUserID(r), req.Title, req.Type)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, room)
}

func (h *Handlers) ListRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.uc.Rooms.List(r.Context(), mustUserID(r))
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rooms)
}

func (h *Handlers) GetRoom(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	room, err := h.uc.Rooms.Get(r.Context(), mustUserID(r), roomID)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (h *Handlers) ListRoomMembers(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	members, err := h.uc.Rooms.Members(r.Context(), mustUserID(r), roomID)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, members)
}

func (h *Handlers) InviteToRoom(w http.ResponseWriter, r *http.Request) {
	// MVP stub: returns placeholder invite_code.
	writeJSON(w, http.StatusOK, map[string]any{"invite_code": "stub"})
}

func (h *Handlers) JoinRoom(w http.ResponseWriter, r *http.Request) {
	// MVP stub: accept any invite_code and do nothing.
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

