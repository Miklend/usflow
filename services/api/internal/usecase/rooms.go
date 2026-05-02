package usecase

import (
	"context"

	"usflow/services/api/internal/domain"
	"usflow/services/api/internal/repository"
)

type RoomsUsecase struct {
	repos repository.Repos
}

func (uc *RoomsUsecase) Create(ctx context.Context, userID string, title string, t domain.RoomType) (domain.Room, error) {
	if title == "" {
		return domain.Room{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "title is required"}
	}
	maxMembers := 0
	switch t {
	case domain.RoomTypePair:
		maxMembers = 2
	case domain.RoomTypeGroup:
		maxMembers = 6
	default:
		return domain.Room{}, &domain.AppError{Code: domain.ErrorCodeBadRequest, Message: "invalid room type"}
	}

	room, err := uc.repos.Rooms.CreateRoom(ctx, domain.Room{
		Title:      title,
		Type:       t,
		CreatedBy:  userID,
		MaxMembers: maxMembers,
	})
	if err != nil {
		return domain.Room{}, err
	}
	_, err = uc.repos.Rooms.AddRoomMember(ctx, domain.RoomMember{
		RoomID: room.ID,
		UserID: userID,
		Role:   domain.MemberRoleOwner,
		Status: domain.MemberStatusActive,
	})
	if err != nil {
		return domain.Room{}, err
	}
	return room, nil
}

func (uc *RoomsUsecase) List(ctx context.Context, userID string) ([]domain.Room, error) {
	return uc.repos.Rooms.ListRoomsForUser(ctx, userID)
}

func (uc *RoomsUsecase) Get(ctx context.Context, userID, roomID string) (domain.Room, error) {
	room, err := uc.repos.Rooms.GetRoomForUser(ctx, roomID, userID)
	if err != nil {
		if isNotFound(err) {
			return domain.Room{}, &domain.AppError{Code: domain.ErrorCodeNotFound, Message: "room not found"}
		}
		return domain.Room{}, err
	}
	return room, nil
}

func (uc *RoomsUsecase) Members(ctx context.Context, userID, roomID string) ([]domain.RoomMemberUser, error) {
	if ok, err := uc.repos.Rooms.IsUserActiveMember(ctx, roomID, userID); err != nil {
		return nil, err
	} else if !ok {
		return nil, &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "user is not a room member"}
	}
	return uc.repos.Rooms.ListRoomMembers(ctx, roomID)
}

type RoomActivityItem struct {
	Activity       domain.Activity        `json:"activity"`
	ActivityGroup  *domain.ActivityGroup  `json:"activity_group,omitempty"`
	LikesCount     int                   `json:"likes_count"`
	DislikesCount  int                   `json:"dislikes_count"`
	MembersCount   int                   `json:"members_count"`
	RequiredLikes  int                   `json:"required_likes"`
	IsMatched      bool                  `json:"is_matched"`
	Voters         []domain.Voter        `json:"voters"`
	PendingVoters  []string              `json:"pending_voters"`
}

func (uc *RoomsUsecase) Activities(ctx context.Context, userID, roomID string) ([]RoomActivityItem, error) {
	ok, err := uc.repos.Rooms.IsUserActiveMember(ctx, roomID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, &domain.AppError{Code: domain.ErrorCodeForbidden, Message: "user is not a room member"}
	}

	realMembers, err := uc.repos.Rooms.ListRoomMembers(ctx, roomID)
	if err != nil {
		return nil, err
	}
	testMembers, err := uc.repos.TestMembers.ListByRoom(ctx, roomID)
	if err != nil {
		return nil, err
	}
	membersCount := 0
	for _, m := range realMembers {
		if m.Status == domain.MemberStatusActive {
			membersCount++
		}
	}
	membersCount += len(testMembers)
	required := RequiredLikes(membersCount)

	activities, err := uc.repos.Activities.ListVisibleInRoom(ctx, roomID, userID)
	if err != nil {
		return nil, err
	}

	// Static roster names for pending calculation.
	type actorKey struct {
		typ domain.SwipeActorType
		id  string
	}
	roster := make(map[actorKey]string)
	for _, m := range realMembers {
		if m.Status != domain.MemberStatusActive {
			continue
		}
		uid := m.UserID
		roster[actorKey{typ: domain.SwipeActorTypeUser, id: uid}] = m.UserName
	}
	for _, tm := range testMembers {
		roster[actorKey{typ: domain.SwipeActorTypeTestMember, id: tm.ID}] = tm.Name
	}

	var out []RoomActivityItem
	for _, awg := range activities {
		likes, err := uc.repos.Swipes.CountByValue(ctx, roomID, awg.ID, domain.SwipeValueLike)
		if err != nil {
			return nil, err
		}
		dislikes, err := uc.repos.Swipes.CountByValue(ctx, roomID, awg.ID, domain.SwipeValueDislike)
		if err != nil {
			return nil, err
		}
		isMatched := IsMajorityMatched(likes, membersCount)
		voters, err := uc.repos.Swipes.ListVoters(ctx, roomID, awg.ID)
		if err != nil {
			return nil, err
		}
		voted := make(map[actorKey]bool)
		for _, v := range voters {
			switch v.ActorType {
			case domain.SwipeActorTypeUser:
				if v.UserID != nil {
					voted[actorKey{typ: domain.SwipeActorTypeUser, id: *v.UserID}] = true
				}
			case domain.SwipeActorTypeTestMember:
				if v.TestMemberID != nil {
					voted[actorKey{typ: domain.SwipeActorTypeTestMember, id: *v.TestMemberID}] = true
				}
			}
		}
		var pending []string
		for k, name := range roster {
			if !voted[k] {
				pending = append(pending, name)
			}
		}
		out = append(out, RoomActivityItem{
			Activity:      awg.Activity,
			ActivityGroup: awg.Group,
			LikesCount:    likes,
			DislikesCount: dislikes,
			MembersCount:  membersCount,
			RequiredLikes: required,
			IsMatched:     isMatched,
			Voters:        voters,
			PendingVoters: pending,
		})
	}
	return out, nil
}

func isNotFound(err error) bool {
	// pgx.ErrNoRows is returned by postgres repos; keep helper here to avoid imports.
	return err != nil && (err.Error() == "no rows in result set")
}
