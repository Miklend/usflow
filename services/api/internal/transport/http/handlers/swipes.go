package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"usflow/services/api/internal/domain"
)

type swipeReq struct {
	ActorType    domain.SwipeActorType `json:"actor_type"`
	TestMemberID *string              `json:"test_member_id,omitempty"`
	Value        domain.SwipeValue    `json:"value"`
}

func (h *Handlers) CreateOrUpdateSwipe(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "room_id")
	activityID := chi.URLParam(r, "activity_id")
	var req swipeReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	res, err := h.uc.Swipes.Vote(r.Context(), mustUserID(r), roomID, activityID, req.ActorType, req.TestMemberID, req.Value)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

