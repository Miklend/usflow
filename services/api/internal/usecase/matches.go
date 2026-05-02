package usecase

import (
	"context"

	"usflow/services/api/internal/domain"
	"usflow/services/api/internal/repository"
)

type MatchesUsecase struct {
	repos repository.Repos
}

func (uc *MatchesUsecase) ListByRoom(ctx context.Context, userID, roomID string) ([]domain.Match, error) {
	return uc.repos.Matches.ListByRoom(ctx, roomID, userID)
}

func (uc *MatchesUsecase) Get(ctx context.Context, userID, matchID string) (domain.Match, error) {
	m, err := uc.repos.Matches.GetByIDForUser(ctx, matchID, userID)
	if err != nil {
		if isNotFound(err) {
			return domain.Match{}, &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "match not found"}
		}
		return domain.Match{}, err
	}
	return m, nil
}

