package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/domain"
)

type SwipesRepo struct {
	pool *pgxpool.Pool
}

func (r *SwipesRepo) UpsertUserSwipe(ctx context.Context, roomID, activityID, userID string, value domain.SwipeValue) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO swipes (room_id, activity_id, actor_type, user_id, value)
		VALUES ($1, $2, 'user', $3, $4)
		ON CONFLICT (room_id, activity_id, user_id) WHERE user_id IS NOT NULL
		DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, roomID, activityID, userID, value)
	return err
}

func (r *SwipesRepo) UpsertTestMemberSwipe(ctx context.Context, roomID, activityID, testMemberID string, value domain.SwipeValue) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO swipes (room_id, activity_id, actor_type, test_member_id, value)
		VALUES ($1, $2, 'test_member', $3, $4)
		ON CONFLICT (room_id, activity_id, test_member_id) WHERE test_member_id IS NOT NULL
		DO UPDATE SET value = EXCLUDED.value, updated_at = now()
	`, roomID, activityID, testMemberID, value)
	return err
}

func (r *SwipesRepo) CountByValue(ctx context.Context, roomID, activityID string, value domain.SwipeValue) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM swipes
		WHERE room_id = $1 AND activity_id = $2 AND value = $3
	`, roomID, activityID, value).Scan(&n)
	return n, err
}

func (r *SwipesRepo) ListVoters(ctx context.Context, roomID, activityID string) ([]domain.Voter, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
		  s.actor_type,
		  s.user_id, u.name,
		  s.test_member_id, tm.name,
		  s.value
		FROM swipes s
		LEFT JOIN users u ON u.id = s.user_id
		LEFT JOIN test_members tm ON tm.id = s.test_member_id
		WHERE s.room_id = $1 AND s.activity_id = $2
		ORDER BY s.updated_at DESC
	`, roomID, activityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Voter
	for rows.Next() {
		var v domain.Voter
		var userID *string
		var userName *string
		var testID *string
		var testName *string
		if err := rows.Scan(&v.ActorType, &userID, &userName, &testID, &testName, &v.Value); err != nil {
			return nil, err
		}
		v.UserID = userID
		v.UserName = userName
		v.TestMemberID = testID
		v.TestName = testName
		out = append(out, v)
	}
	return out, rows.Err()
}
