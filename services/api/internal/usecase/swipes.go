package usecase

import (
	"context"

	"usflow/services/api/internal/domain"
	"usflow/services/api/internal/repository"
)

type SwipesUsecase struct {
	repos repository.Repos
	clk   repository.Clock
}

type SwipeResult struct {
	ActivityID     string `json:"activity_id"`
	RoomID         string `json:"room_id"`
	LikesCount     int    `json:"likes_count"`
	MembersCount   int    `json:"members_count"`
	RequiredLikes  int    `json:"required_likes"`
	IsMatched      bool   `json:"is_matched"`
	MatchID        *string `json:"match_id,omitempty"`
}

func (uc *SwipesUsecase) Vote(ctx context.Context, userID, roomID, activityID string, actorType domain.SwipeActorType, testMemberID *string, value domain.SwipeValue) (SwipeResult, error) {
	ok, err := uc.repos.Activities.IsVisibleInRoom(ctx, activityID, roomID)
	if err != nil {
		return SwipeResult{}, err
	}
	if !ok {
		return SwipeResult{}, &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "activity is not visible in this room"}
	}
	isMember, err := uc.repos.Rooms.IsUserActiveMember(ctx, roomID, userID)
	if err != nil {
		return SwipeResult{}, err
	}
	if !isMember {
		return SwipeResult{}, &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "user is not a room member"}
	}

	switch actorType {
	case domain.SwipeActorTypeUser:
		if err := uc.repos.Swipes.UpsertUserSwipe(ctx, roomID, activityID, userID, value); err != nil {
			return SwipeResult{}, err
		}
	case domain.SwipeActorTypeTestMember:
		if testMemberID == nil || *testMemberID == "" {
			return SwipeResult{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "test_member_id is required"}
		}
		tm, err := uc.repos.TestMembers.GetByID(ctx, *testMemberID)
		if err != nil {
			if isNotFound(err) {
				return SwipeResult{}, &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "test member not found"}
			}
			return SwipeResult{}, err
		}
		if tm.RoomID != roomID {
			return SwipeResult{}, &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "test member does not belong to this room"}
		}
		if err := uc.repos.Swipes.UpsertTestMemberSwipe(ctx, roomID, activityID, *testMemberID, value); err != nil {
			return SwipeResult{}, err
		}
	default:
		return SwipeResult{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "invalid actor_type"}
	}

	likes, err := uc.repos.Swipes.CountByValue(ctx, roomID, activityID, domain.SwipeValueLike)
	if err != nil {
		return SwipeResult{}, err
	}
	activeMembers, err := uc.repos.Rooms.CountActiveRoomMembers(ctx, roomID)
	if err != nil {
		return SwipeResult{}, err
	}
	testMembers, err := uc.repos.TestMembers.ListByRoom(ctx, roomID)
	if err != nil {
		return SwipeResult{}, err
	}
	membersCount := activeMembers + len(testMembers)
	required := RequiredLikes(membersCount)
	isMatched := IsMajorityMatched(likes, membersCount)

	var matchID *string
	if isMatched {
		existing, ok, err := uc.repos.Matches.GetByRoomActivity(ctx, roomID, activityID)
		if err != nil {
			return SwipeResult{}, err
		}
		if !ok {
			m, err := uc.repos.Matches.Create(ctx, domain.Match{
				RoomID:        roomID,
				ActivityID:    activityID,
				MatchedByRule: "majority",
				LikesCount:    likes,
				MembersCount:  membersCount,
			})
			if err != nil {
				return SwipeResult{}, err
			}
			matchID = &m.ID
		} else {
			matchID = &existing.ID
		}
	}

	return SwipeResult{
		ActivityID:    activityID,
		RoomID:        roomID,
		LikesCount:    likes,
		MembersCount:  membersCount,
		RequiredLikes: required,
		IsMatched:     isMatched,
		MatchID:       matchID,
	}, nil
}
