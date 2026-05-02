package repository

import (
	"context"
	"time"

	"usflow/services/api/internal/domain"
)

type Repos struct {
	Users          UsersRepo
	Rooms          RoomsRepo
	TestMembers    TestMembersRepo
	ActivityGroups ActivityGroupsRepo
	Activities     ActivitiesRepo
	Swipes         SwipesRepo
	Matches        MatchesRepo
}

type UsersRepo interface {
	UpsertTelegramUser(ctx context.Context, telegramID int64, name string) (domain.User, error)
	GetByID(ctx context.Context, id string) (domain.User, error)
}

type RoomsRepo interface {
	CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error)
	AddRoomMember(ctx context.Context, rm domain.RoomMember) (domain.RoomMember, error)
	GetRoomForUser(ctx context.Context, roomID string, userID string) (domain.Room, error)
	ListRoomsForUser(ctx context.Context, userID string) ([]domain.Room, error)
	ListRoomMembers(ctx context.Context, roomID string) ([]domain.RoomMemberUser, error)
	CountActiveRoomMembers(ctx context.Context, roomID string) (int, error)
	IsUserActiveMember(ctx context.Context, roomID string, userID string) (bool, error)
}

type TestMembersRepo interface {
	Create(ctx context.Context, tm domain.TestMember) (domain.TestMember, error)
	ListByRoom(ctx context.Context, roomID string) ([]domain.TestMember, error)
	DeleteForUser(ctx context.Context, testMemberID string, userID string) error
	GetByID(ctx context.Context, testMemberID string) (domain.TestMember, error)
}

type ActivityGroupsRepo interface {
	Create(ctx context.Context, g domain.ActivityGroup) (domain.ActivityGroup, error)
	ListByUser(ctx context.Context, userID string) ([]domain.ActivityGroup, error)
	GetByIDForUser(ctx context.Context, id string, userID string) (domain.ActivityGroup, error)
	UpdateTitle(ctx context.Context, id string, userID string, title string) (domain.ActivityGroup, error)
	Delete(ctx context.Context, id string, userID string) error
	EnsureDefault(ctx context.Context, userID string, title string) (domain.ActivityGroup, error)
}

type ActivitiesRepo interface {
	Create(ctx context.Context, a domain.Activity) (domain.Activity, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Activity, error)
	GetByIDForUser(ctx context.Context, id string, userID string) (domain.Activity, error)
	Update(ctx context.Context, a domain.Activity) (domain.Activity, error)
	Delete(ctx context.Context, id string, userID string) error
	ReplaceVisibility(ctx context.Context, activityID string, roomIDs []string) error
	ListVisibleInRoom(ctx context.Context, roomID string, userID string) ([]domain.ActivityWithGroup, error)
	IsVisibleInRoom(ctx context.Context, activityID string, roomID string) (bool, error)
}

type SwipesRepo interface {
	UpsertUserSwipe(ctx context.Context, roomID, activityID, userID string, value domain.SwipeValue) error
	UpsertTestMemberSwipe(ctx context.Context, roomID, activityID, testMemberID string, value domain.SwipeValue) error
	CountByValue(ctx context.Context, roomID, activityID string, value domain.SwipeValue) (int, error)
	ListVoters(ctx context.Context, roomID, activityID string) ([]domain.Voter, error)
}

type MatchesRepo interface {
	GetByRoomActivity(ctx context.Context, roomID, activityID string) (domain.Match, bool, error)
	Create(ctx context.Context, m domain.Match) (domain.Match, error)
	ListByRoom(ctx context.Context, roomID string, userID string) ([]domain.Match, error)
	GetByIDForUser(ctx context.Context, matchID string, userID string) (domain.Match, error)
}

// Utility for auditable created_at in tests.
type Clock interface {
	Now() time.Time
}

