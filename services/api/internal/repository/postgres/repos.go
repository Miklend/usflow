package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/repository"
)

func New(pool *pgxpool.Pool) repository.Repos {
	return repository.Repos{
		Users:          &UsersRepo{pool: pool},
		Rooms:          &RoomsRepo{pool: pool},
		TestMembers:    &TestMembersRepo{pool: pool},
		ActivityGroups: &ActivityGroupsRepo{pool: pool},
		Activities:     &ActivitiesRepo{pool: pool},
		Swipes:         &SwipesRepo{pool: pool},
		Matches:        &MatchesRepo{pool: pool},
	}
}
