package handlers

import (
	"encoding/json"
	"net/http"
)

type authTelegramReq struct {
	TelegramID int64  `json:"telegram_id"`
	Name       string `json:"name"`
}

func (h *Handlers) AuthTelegram(w http.ResponseWriter, r *http.Request) {
	var req authTelegramReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	u, tok, err := h.uc.Auth.Telegram(r.Context(), req.TelegramID, req.Name)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": u, "token": tok})
}

type authTelegramWebAppReq struct {
	InitData string `json:"init_data"`
}

func (h *Handlers) AuthTelegramWebApp(w http.ResponseWriter, r *http.Request) {
	var req authTelegramWebAppReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeAppErr(w, errBadRequest("invalid json"))
		return
	}
	u, tok, err := h.uc.Auth.TelegramWebApp(r.Context(), req.InitData)
	if err != nil {
		writeAppErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": u, "token": tok})
}

