package usecase

import (
	"context"

	"usflow/services/api/internal/domain"
	"usflow/services/api/internal/repository"
)

type TestMembersUsecase struct {
	repos repository.Repos
}

func (uc *TestMembersUsecase) Create(ctx context.Context, userID, roomID, name string) (domain.TestMember, error) {
	if name == "" {
		return domain.TestMember{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "name is required"}
	}
	ok, err := uc.repos.Rooms.IsUserActiveMember(ctx, roomID, userID)
	if err != nil {
		return domain.TestMember{}, err
	}
	if !ok {
		return domain.TestMember{}, &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "user is not a room member"}
	}
	return uc.repos.TestMembers.Create(ctx, domain.TestMember{RoomID: roomID, Name: name, CreatedBy: userID})
}

func (uc *TestMembersUsecase) List(ctx context.Context, userID, roomID string) ([]domain.TestMember, error) {
	ok, err := uc.repos.Rooms.IsUserActiveMember(ctx, roomID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "user is not a room member"}
	}
	return uc.repos.TestMembers.ListByRoom(ctx, roomID)
}

func (uc *TestMembersUsecase) Delete(ctx context.Context, userID, testMemberID string) error {
	// MVP: allow only creator to delete.
	if err := uc.repos.TestMembers.DeleteForUser(ctx, testMemberID, userID); err != nil {
		if isNotFound(err) {
			return &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "test member not found"}
		}
		return err
	}
	return nil
}

