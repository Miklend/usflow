package usecase

import (
	"context"

	"usflow/services/api/internal/domain"
	"usflow/services/api/internal/repository"
)

type ActivitiesUsecase struct {
	repos repository.Repos
}

func (uc *ActivitiesUsecase) Create(ctx context.Context, userID string, activityGroupID *string, title, description string, roomIDs []string) (domain.Activity, error) {
	if title == "" {
		return domain.Activity{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "title is required"}
	}
	for _, roomID := range roomIDs {
		ok, err := uc.repos.Rooms.IsUserActiveMember(ctx, roomID, userID)
		if err != nil {
			return domain.Activity{}, err
		}
		if !ok {
			return domain.Activity{}, &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "user is not a room member"}
		}
	}

	a, err := uc.repos.Activities.Create(ctx, domain.Activity{
		CreatedBy:       userID,
		ActivityGroupID: activityGroupID,
		Title:           title,
		Description:     description,
	})
	if err != nil {
		return domain.Activity{}, err
	}
	if len(roomIDs) > 0 {
		if err := uc.repos.Activities.ReplaceVisibility(ctx, a.ID, roomIDs); err != nil {
			return domain.Activity{}, err
		}
	}
	return a, nil
}

func (uc *ActivitiesUsecase) List(ctx context.Context, userID string) ([]domain.Activity, error) {
	return uc.repos.Activities.ListByUser(ctx, userID)
}

func (uc *ActivitiesUsecase) Get(ctx context.Context, userID, id string) (domain.Activity, error) {
	a, err := uc.repos.Activities.GetByIDForUser(ctx, id, userID)
	if err != nil {
		if isNotFound(err) {
			return domain.Activity{}, &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "activity not found"}
		}
		return domain.Activity{}, err
	}
	return a, nil
}

func (uc *ActivitiesUsecase) Update(ctx context.Context, userID, id string, activityGroupID *string, title, description string) (domain.Activity, error) {
	if title == "" {
		return domain.Activity{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "title is required"}
	}
	a, err := uc.repos.Activities.Update(ctx, domain.Activity{
		ID:              id,
		CreatedBy:       userID,
		ActivityGroupID: activityGroupID,
		Title:           title,
		Description:     description,
	})
	if err != nil {
		if isNotFound(err) {
			return domain.Activity{}, &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "activity not found"}
		}
		return domain.Activity{}, err
	}
	return a, nil
}

func (uc *ActivitiesUsecase) Delete(ctx context.Context, userID, id string) error {
	if err := uc.repos.Activities.Delete(ctx, id, userID); err != nil {
		if isNotFound(err) {
			return &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "activity not found"}
		}
		return err
	}
	return nil
}

func (uc *ActivitiesUsecase) ReplaceVisibility(ctx context.Context, userID, activityID string, roomIDs []string) error {
	// ownership check: only created_by can update visibility
	if _, err := uc.Get(ctx, userID, activityID); err != nil {
		return err
	}
	for _, roomID := range roomIDs {
		ok, err := uc.repos.Rooms.IsUserActiveMember(ctx, roomID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "user is not a room member"}
		}
	}
	return uc.repos.Activities.ReplaceVisibility(ctx, activityID, roomIDs)
}

