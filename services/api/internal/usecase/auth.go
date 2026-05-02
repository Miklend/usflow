package usecase

import (
	"context"

	"usflow/services/api/internal/auth"
	"usflow/services/api/internal/domain"
	"usflow/services/api/internal/repository"
)

type AuthUsecase struct {
	repos          repository.Repos
	jwt            *auth.JWT
	devAuthEnabled bool
	telegramToken  string
}

func NewAuthUsecase(repos repository.Repos, jwtSvc *auth.JWT, devAuthEnabled bool, telegramToken string) *AuthUsecase {
	return &AuthUsecase{repos: repos, jwt: jwtSvc, devAuthEnabled: devAuthEnabled, telegramToken: telegramToken}
}

func (uc *AuthUsecase) Telegram(ctx context.Context, telegramID int64, name string) (domain.User, string, error) {
	if telegramID <= 0 || name == "" {
		return domain.User{}, "", &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "telegram_id and name are required"}
	}
	u, err := uc.repos.Users.UpsertTelegramUser(ctx, telegramID, name)
	if err != nil {
		return domain.User{}, "", err
	}
	tok, err := uc.jwt.Mint(u.ID)
	return u, tok, err
}

func (uc *AuthUsecase) TelegramWebApp(ctx context.Context, initData string) (domain.User, string, error) {
	if initData == "" {
		return domain.User{}, "", &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "init_data is required"}
	}

	if uc.devAuthEnabled && initData == "dev" {
		return uc.Telegram(ctx, 999000111, "Dev User")
	}

	if uc.telegramToken == "" {
		return domain.User{}, "", &domain.AppError{Code: domain.ErrorCodeUnauthorized, Message: "telegram init_data verification is not configured"}
	}

	parsed, err := auth.VerifyTelegramWebAppInitData(initData, uc.telegramToken)
	if err != nil {
		return domain.User{}, "", &domain.AppError{Code: domain.ErrorCodeUnauthorized, Message: "invalid init_data"}
	}
	return uc.Telegram(ctx, parsed.TelegramID, parsed.Name)
}

