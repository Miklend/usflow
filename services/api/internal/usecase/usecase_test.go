package usecase

import (
	"context"
	"testing"

	"usflow/services/api/internal/domain"
	"usflow/services/api/internal/repository"
)

type fakeRoomsRepo struct {
	created []domain.Room
	activeCount int
	isMember bool
}

func (f *fakeRoomsRepo) CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error) {
	room.ID = "room1"
	f.created = append(f.created, room)
	return room, nil
}
func (f *fakeRoomsRepo) AddRoomMember(ctx context.Context, rm domain.RoomMember) (domain.RoomMember, error) {
	rm.ID = "rm1"
	return rm, nil
}
func (f *fakeRoomsRepo) GetRoomForUser(ctx context.Context, roomID string, userID string) (domain.Room, error) {
	return domain.Room{}, nil
}
func (f *fakeRoomsRepo) ListRoomsForUser(ctx context.Context, userID string) ([]domain.Room, error) {
	return nil, nil
}
func (f *fakeRoomsRepo) ListRoomMembers(ctx context.Context, roomID string) ([]domain.RoomMemberUser, error) {
	return nil, nil
}
func (f *fakeRoomsRepo) CountActiveRoomMembers(ctx context.Context, roomID string) (int, error) {
	return f.activeCount, nil
}
func (f *fakeRoomsRepo) IsUserActiveMember(ctx context.Context, roomID string, userID string) (bool, error) {
	return f.isMember, nil
}

type fakeTestMembersRepo struct {
	list []domain.TestMember
	byID map[string]domain.TestMember
}

func (f *fakeTestMembersRepo) Create(ctx context.Context, tm domain.TestMember) (domain.TestMember, error) { return tm, nil }
func (f *fakeTestMembersRepo) ListByRoom(ctx context.Context, roomID string) ([]domain.TestMember, error) {
	return f.list, nil
}
func (f *fakeTestMembersRepo) DeleteForUser(ctx context.Context, testMemberID string, userID string) error { return nil }
func (f *fakeTestMembersRepo) GetByID(ctx context.Context, testMemberID string) (domain.TestMember, error) {
	return f.byID[testMemberID], nil
}

type fakeActivitiesRepo struct {
	visible map[[2]string]bool
	visibilitySets [][]string
}

func (f *fakeActivitiesRepo) Create(ctx context.Context, a domain.Activity) (domain.Activity, error) { a.ID = "a1"; return a, nil }
func (f *fakeActivitiesRepo) ListByUser(ctx context.Context, userID string) ([]domain.Activity, error) { return nil, nil }
func (f *fakeActivitiesRepo) GetByIDForUser(ctx context.Context, id string, userID string) (domain.Activity, error) { return domain.Activity{}, nil }
func (f *fakeActivitiesRepo) Update(ctx context.Context, a domain.Activity) (domain.Activity, error) { return a, nil }
func (f *fakeActivitiesRepo) Delete(ctx context.Context, id string, userID string) error { return nil }
func (f *fakeActivitiesRepo) ReplaceVisibility(ctx context.Context, activityID string, roomIDs []string) error {
	cpy := append([]string(nil), roomIDs...)
	f.visibilitySets = append(f.visibilitySets, cpy)
	return nil
}
func (f *fakeActivitiesRepo) ListVisibleInRoom(ctx context.Context, roomID string, userID string) ([]domain.ActivityWithGroup, error) {
	return nil, nil
}
func (f *fakeActivitiesRepo) IsVisibleInRoom(ctx context.Context, activityID string, roomID string) (bool, error) {
	if f.visible == nil {
		return true, nil
	}
	return f.visible[[2]string{activityID, roomID}], nil
}

type fakeSwipesRepo struct {
	user map[[3]string]domain.SwipeValue
	test map[[3]string]domain.SwipeValue
}

func (f *fakeSwipesRepo) UpsertUserSwipe(ctx context.Context, roomID, activityID, userID string, value domain.SwipeValue) error {
	if f.user == nil {
		f.user = make(map[[3]string]domain.SwipeValue)
	}
	f.user[[3]string{roomID, activityID, userID}] = value
	return nil
}

func (f *fakeSwipesRepo) UpsertTestMemberSwipe(ctx context.Context, roomID, activityID, testMemberID string, value domain.SwipeValue) error {
	if f.test == nil {
		f.test = make(map[[3]string]domain.SwipeValue)
	}
	f.test[[3]string{roomID, activityID, testMemberID}] = value
	return nil
}

func (f *fakeSwipesRepo) CountByValue(ctx context.Context, roomID, activityID string, value domain.SwipeValue) (int, error) {
	n := 0
	for k, v := range f.user {
		if k[0] == roomID && k[1] == activityID && v == value {
			n++
		}
	}
	for k, v := range f.test {
		if k[0] == roomID && k[1] == activityID && v == value {
			n++
		}
	}
	return n, nil
}

func (f *fakeSwipesRepo) ListVoters(ctx context.Context, roomID, activityID string) ([]domain.Voter, error) { return nil, nil }

type fakeMatchesRepo struct {
	byKey map[[2]string]domain.Match
	created int
}

func (f *fakeMatchesRepo) GetByRoomActivity(ctx context.Context, roomID, activityID string) (domain.Match, bool, error) {
	if f.byKey == nil {
		return domain.Match{}, false, nil
	}
	m, ok := f.byKey[[2]string{roomID, activityID}]
	return m, ok, nil
}

func (f *fakeMatchesRepo) Create(ctx context.Context, m domain.Match) (domain.Match, error) {
	f.created++
	m.ID = "match1"
	if f.byKey == nil {
		f.byKey = make(map[[2]string]domain.Match)
	}
	f.byKey[[2]string{m.RoomID, m.ActivityID}] = m
	return m, nil
}

func (f *fakeMatchesRepo) ListByRoom(ctx context.Context, roomID string, userID string) ([]domain.Match, error) { return nil, nil }
func (f *fakeMatchesRepo) GetByIDForUser(ctx context.Context, matchID string, userID string) (domain.Match, error) { return domain.Match{}, nil }

type fakeUsersRepo struct{}

func (f *fakeUsersRepo) UpsertTelegramUser(ctx context.Context, telegramID int64, name string) (domain.User, error) { return domain.User{}, nil }
func (f *fakeUsersRepo) GetByID(ctx context.Context, id string) (domain.User, error) { return domain.User{}, nil }

type fakeActivityGroupsRepo struct{}

func (f *fakeActivityGroupsRepo) Create(ctx context.Context, g domain.ActivityGroup) (domain.ActivityGroup, error) { return g, nil }
func (f *fakeActivityGroupsRepo) ListByUser(ctx context.Context, userID string) ([]domain.ActivityGroup, error) { return nil, nil }
func (f *fakeActivityGroupsRepo) GetByIDForUser(ctx context.Context, id string, userID string) (domain.ActivityGroup, error) { return domain.ActivityGroup{}, nil }
func (f *fakeActivityGroupsRepo) UpdateTitle(ctx context.Context, id string, userID string, title string) (domain.ActivityGroup, error) {
	return domain.ActivityGroup{ID: id, UserID: userID, Title: title}, nil
}
func (f *fakeActivityGroupsRepo) Delete(ctx context.Context, id string, userID string) error { return nil }
func (f *fakeActivityGroupsRepo) EnsureDefault(ctx context.Context, userID string, title string) (domain.ActivityGroup, error) {
	return domain.ActivityGroup{ID: "g1", UserID: userID, Title: title}, nil
}

func TestCreateRoomPairMaxMembers2(t *testing.T) {
	roomsRepo := &fakeRoomsRepo{isMember: true}
	repos := repository.Repos{
		Users:          &fakeUsersRepo{},
		Rooms:          roomsRepo,
		TestMembers:    &fakeTestMembersRepo{},
		ActivityGroups: &fakeActivityGroupsRepo{},
		Activities:     &fakeActivitiesRepo{},
		Swipes:         &fakeSwipesRepo{},
		Matches:        &fakeMatchesRepo{},
	}
	uc := &RoomsUsecase{repos: repos}
	room, err := uc.Create(context.Background(), "u1", "Пара", domain.RoomTypePair)
	if err != nil {
		t.Fatal(err)
	}
	if room.MaxMembers != 2 {
		t.Fatalf("expected max_members=2, got %d", room.MaxMembers)
	}
}

func TestCreateRoomGroupMaxMembers6(t *testing.T) {
	roomsRepo := &fakeRoomsRepo{isMember: true}
	repos := repository.Repos{
		Users:          &fakeUsersRepo{},
		Rooms:          roomsRepo,
		TestMembers:    &fakeTestMembersRepo{},
		ActivityGroups: &fakeActivityGroupsRepo{},
		Activities:     &fakeActivitiesRepo{},
		Swipes:         &fakeSwipesRepo{},
		Matches:        &fakeMatchesRepo{},
	}
	uc := &RoomsUsecase{repos: repos}
	room, err := uc.Create(context.Background(), "u1", "Друзья", domain.RoomTypeGroup)
	if err != nil {
		t.Fatal(err)
	}
	if room.MaxMembers != 6 {
		t.Fatalf("expected max_members=6, got %d", room.MaxMembers)
	}
}

func TestActivityVisibilityMultipleRooms(t *testing.T) {
	actRepo := &fakeActivitiesRepo{}
	repos := repository.Repos{
		Users:          &fakeUsersRepo{},
		Rooms:          &fakeRoomsRepo{isMember: true},
		TestMembers:    &fakeTestMembersRepo{},
		ActivityGroups: &fakeActivityGroupsRepo{},
		Activities:     actRepo,
		Swipes:         &fakeSwipesRepo{},
		Matches:        &fakeMatchesRepo{},
	}
	uc := &ActivitiesUsecase{repos: repos}
	_, err := uc.Create(context.Background(), "u1", nil, "A", "", []string{"r1", "r2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(actRepo.visibilitySets) != 1 || len(actRepo.visibilitySets[0]) != 2 {
		t.Fatalf("expected ReplaceVisibility called with 2 rooms, got %#v", actRepo.visibilitySets)
	}
}

func TestMajorityCalculation(t *testing.T) {
	cases := []struct {
		likes, members int
		matched        bool
	}{
		{2, 2, true},
		{2, 3, true},
		{2, 4, false},
		{3, 4, true},
	}
	for _, c := range cases {
		if got := IsMajorityMatched(c.likes, c.members); got != c.matched {
			t.Fatalf("likes=%d members=%d expected %v got %v", c.likes, c.members, c.matched, got)
		}
	}
}

func TestSwipeUpsertUpdatesVote(t *testing.T) {
	swipes := &fakeSwipesRepo{}
	matches := &fakeMatchesRepo{}
	repos := repository.Repos{
		Users:          &fakeUsersRepo{},
		Rooms:          &fakeRoomsRepo{activeCount: 2, isMember: true},
		TestMembers:    &fakeTestMembersRepo{list: nil, byID: map[string]domain.TestMember{}},
		ActivityGroups: &fakeActivityGroupsRepo{},
		Activities:     &fakeActivitiesRepo{visible: map[[2]string]bool{{"a1", "r1"}: true}},
		Swipes:         swipes,
		Matches:        matches,
	}
	uc := &SwipesUsecase{repos: repos, clk: clock{}}
	_, err := uc.Vote(context.Background(), "u1", "r1", "a1", domain.SwipeActorTypeUser, nil, domain.SwipeValueDislike)
	if err != nil {
		t.Fatal(err)
	}
	_, err = uc.Vote(context.Background(), "u1", "r1", "a1", domain.SwipeActorTypeUser, nil, domain.SwipeValueLike)
	if err != nil {
		t.Fatal(err)
	}
	likes, _ := swipes.CountByValue(context.Background(), "r1", "a1", domain.SwipeValueLike)
	dislikes, _ := swipes.CountByValue(context.Background(), "r1", "a1", domain.SwipeValueDislike)
	if likes != 1 || dislikes != 0 {
		t.Fatalf("expected likes=1 dislikes=0, got likes=%d dislikes=%d", likes, dislikes)
	}
}

func TestMatchNotCreatedTwice(t *testing.T) {
	swipes := &fakeSwipesRepo{}
	matches := &fakeMatchesRepo{}
	repos := repository.Repos{
		Users:          &fakeUsersRepo{},
		Rooms:          &fakeRoomsRepo{activeCount: 2, isMember: true},
		TestMembers:    &fakeTestMembersRepo{list: nil, byID: map[string]domain.TestMember{}},
		ActivityGroups: &fakeActivityGroupsRepo{},
		Activities:     &fakeActivitiesRepo{visible: map[[2]string]bool{{"a1", "r1"}: true}},
		Swipes:         swipes,
		Matches:        matches,
	}
	uc := &SwipesUsecase{repos: repos, clk: clock{}}
	_, _ = uc.Vote(context.Background(), "u1", "r1", "a1", domain.SwipeActorTypeUser, nil, domain.SwipeValueLike)
	_, _ = uc.Vote(context.Background(), "u2", "r1", "a1", domain.SwipeActorTypeUser, nil, domain.SwipeValueLike)

	if matches.created != 1 {
		t.Fatalf("expected 1 match create, got %d", matches.created)
	}
	_, _ = uc.Vote(context.Background(), "u1", "r1", "a1", domain.SwipeActorTypeUser, nil, domain.SwipeValueLike)
	if matches.created != 1 {
		t.Fatalf("expected still 1 match create, got %d", matches.created)
	}
}

func TestTestMemberCountsInMembersCount(t *testing.T) {
	swipes := &fakeSwipesRepo{}
	matches := &fakeMatchesRepo{}
	tmRepo := &fakeTestMembersRepo{
		list: []domain.TestMember{{ID: "tm1", RoomID: "r1", Name: "Аня"}},
		byID: map[string]domain.TestMember{"tm1": {ID: "tm1", RoomID: "r1", Name: "Аня"}},
	}
	repos := repository.Repos{
		Users:          &fakeUsersRepo{},
		Rooms:          &fakeRoomsRepo{activeCount: 2, isMember: true},
		TestMembers:    tmRepo,
		ActivityGroups: &fakeActivityGroupsRepo{},
		Activities:     &fakeActivitiesRepo{visible: map[[2]string]bool{{"a1", "r1"}: true}},
		Swipes:         swipes,
		Matches:        matches,
	}
	uc := &SwipesUsecase{repos: repos, clk: clock{}}
	res, err := uc.Vote(context.Background(), "u1", "r1", "a1", domain.SwipeActorTypeUser, nil, domain.SwipeValueLike)
	if err != nil {
		t.Fatal(err)
	}
	if res.MembersCount != 3 {
		t.Fatalf("expected members_count=3, got %d", res.MembersCount)
	}
}
