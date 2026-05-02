package usecase

import (
	"context"

	"usflow/services/api/internal/domain"
	"usflow/services/api/internal/repository"
)

type ActivityGroupsUsecase struct {
	repos repository.Repos
}

func (uc *ActivityGroupsUsecase) Create(ctx context.Context, userID string, title string) (domain.ActivityGroup, error) {
	if title == "" {
		return domain.ActivityGroup{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "title is required"}
	}
	g, err := uc.repos.ActivityGroups.Create(ctx, domain.ActivityGroup{UserID: userID, Title: title})
	if err != nil {
		return domain.ActivityGroup{}, err
	}
	return g, nil
}

func (uc *ActivityGroupsUsecase) EnsureDefault(ctx context.Context, userID string) (domain.ActivityGroup, error) {
	return uc.repos.ActivityGroups.EnsureDefault(ctx, userID, "Без категории")
}

func (uc *ActivityGroupsUsecase) List(ctx context.Context, userID string) ([]domain.ActivityGroup, error) {
	return uc.repos.ActivityGroups.ListByUser(ctx, userID)
}

func (uc *ActivityGroupsUsecase) Get(ctx context.Context, userID, id string) (domain.ActivityGroup, error) {
	g, err := uc.repos.ActivityGroups.GetByIDForUser(ctx, id, userID)
	if err != nil {
		if isNotFound(err) {
			return domain.ActivityGroup{}, &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "activity group not found"}
		}
		return domain.ActivityGroup{}, err
	}
	return g, nil
}

func (uc *ActivityGroupsUsecase) Update(ctx context.Context, userID, id, title string) (domain.ActivityGroup, error) {
	if title == "" {
		return domain.ActivityGroup{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "title is required"}
	}
	g, err := uc.repos.ActivityGroups.UpdateTitle(ctx, id, userID, title)
	if err != nil {
		if isNotFound(err) {
			return domain.ActivityGroup{}, &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "activity group not found"}
		}
		return domain.ActivityGroup{}, err
	}
	return g, nil
}

func (uc *ActivityGroupsUsecase) Delete(ctx context.Context, userID, id string) error {
	if err := uc.repos.ActivityGroups.Delete(ctx, id, userID); err != nil {
		if isNotFound(err) {
			return &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "activity group not found"}
		}
		return err
	}
	return nil
}

