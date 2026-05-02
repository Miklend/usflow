package handlers

import (
	"encoding/json"
	"net/http"

	"usflow/services/api/internal/domain"
	hmw "usflow/services/api/internal/transport/http/middleware"
	"usflow/services/api/internal/usecase"
)

type Deps struct {
	Usecase *usecase.Usecases
}

type Handlers struct {
	uc *usecase.Usecases
}

func New(d Deps) *Handlers { return &Handlers{uc: d.Usecase} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAppErr(w http.ResponseWriter, err error) {
	if ae, ok := err.(*domain.AppError); ok {
		status := http.StatusInternalServerError
		switch ae.Code {
		case domain.ErrorCodeBadRequest:
			status = http.StatusBadRequest
		case domain.ErrorCodeUnauthorized:
			status = http.StatusUnauthorized
		case domain.ErrorCodeForbidden:
			status = http.StatusForbidden
		case domain.ErrorCodeNotFound:
			status = http.StatusNotFound
		case domain.ErrorCodeConflict:
			status = http.StatusConflict
		}
		hmwErr(w, status, ae)
		return
	}
	hmwErr(w, http.StatusInternalServerError, &domain.AppError{Code: domain.ErrorCodeInternal, Message: "internal error"})
}

func hmwErr(w http.ResponseWriter, status int, ae *domain.AppError) {
	// reuse middleware writer
	hmwWriteErr := func(w http.ResponseWriter, status int, err *domain.AppError) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"code":    err.Code,
				"message": err.Message,
			},
		})
	}
	hmwWriteErr(w, status, ae)
}

func mustUserID(r *http.Request) string {
	uid, _ := hmw.UserIDFromContext(r.Context())
	return uid
}

