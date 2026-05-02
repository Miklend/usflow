package usecase

import (
	"time"

	"usflow/services/api/internal/auth"
	"usflow/services/api/internal/repository"
)

type Deps struct {
	Repos          repository.Repos
	JWT            *auth.JWT
	DevAuthEnabled bool
	TelegramToken  string
}

type Usecases struct {
	Auth          *AuthUsecase
	Rooms         *RoomsUsecase
	TestMembers   *TestMembersUsecase
	ActivityGroups *ActivityGroupsUsecase
	Activities    *ActivitiesUsecase
	Swipes        *SwipesUsecase
	Matches       *MatchesUsecase
}

type clock struct{}

func (clock) Now() time.Time { return time.Now().UTC() }

func New(d Deps) *Usecases {
	return &Usecases{
		Auth:           NewAuthUsecase(d.Repos, d.JWT, d.DevAuthEnabled, d.TelegramToken),
		Rooms:          &RoomsUsecase{repos: d.Repos},
		TestMembers:    &TestMembersUsecase{repos: d.Repos},
		ActivityGroups: &ActivityGroupsUsecase{repos: d.Repos},
		Activities:     &ActivitiesUsecase{repos: d.Repos},
		Swipes:         &SwipesUsecase{repos: d.Repos, clk: clock{}},
		Matches:        &MatchesUsecase{repos: d.Repos},
	}
}

