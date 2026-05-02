package middleware

import (
	"context"
	"net/http"
	"strings"

	"usflow/services/api/internal/auth"
	"usflow/services/api/internal/domain"
)

type ctxKey int

const ctxKeyUserID ctxKey = iota + 1

func UserIDFromContext(ctx context.Context) (string, bool) {
	v := ctx.Value(ctxKeyUserID)
	s, ok := v.(string)
	return s, ok && s != ""
}

func JWTAuth(jwtSvc *auth.JWT) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" || !strings.HasPrefix(h, "Bearer ") {
				writeErr(w, http.StatusUnauthorized, &domain.AppError{Code: domain.ErrorCodeUnauthorized, Message: "missing bearer token"})
				return
			}
			token := strings.TrimPrefix(h, "Bearer ")
			claims, err := jwtSvc.Parse(token)
			if err != nil {
				writeErr(w, http.StatusUnauthorized, &domain.AppError{Code: domain.ErrorCodeUnauthorized, Message: "invalid token"})
				return
			}
			ctx := context.WithValue(r.Context(), ctxKeyUserID, claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

