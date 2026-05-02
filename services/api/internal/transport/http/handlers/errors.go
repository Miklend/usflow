package handlers

import "usflow/services/api/internal/domain"

func errBadRequest(msg string) *domain.AppError {
	return &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: msg}
}

