package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type createTestMemberReq struct {
	Name string `json:"name"`
}

func (h *Handlers) CreateTestMember(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	var req createTestMemberReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	tm, err := h.uc.TestMembers.Create(r.Context(), mustUserID(r), roomID, req.Name)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, tm)
}

func (h *Handlers) ListTestMembers(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	items, err := h.uc.TestMembers.List(r.Context(), mustUserID(r), roomID)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *Handlers) DeleteTestMember(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "test_member_id")
	if err := h.uc.TestMembers.Delete(r.Context(), mustUserID(r), id); err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

