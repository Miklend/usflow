package middleware

import (
	"encoding/json"
	"net/http"

	"usflow/services/api/internal/domain"
)

func writeErr(w http.ResponseWriter, status int, err *domain.AppError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]any{
			"code":    err.Code,
			"message": err.Message,
		},
	})
}

