package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/domain"
)

type MatchesRepo struct {
	pool *pgxpool.Pool
}

func (r *MatchesRepo) GetByRoomActivity(ctx context.Context, roomID, activityID string) (domain.Match, bool, error) {
	var m domain.Match
	err := r.pool.QueryRow(ctx, `
		SELECT id, room_id, activity_id, matched_by_rule, likes_count, members_count, created_at
		FROM matches
		WHERE room_id = $1 AND activity_id = $2
	`, roomID, activityID).Scan(&m.ID, &m.RoomID, &m.ActivityID, &m.MatchedByRule, &m.LikesCount, &m.MembersCount, &m.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			return domain.Match{}, false, nil
		}
		return domain.Match{}, false, err
	}
	return m, true, nil
}

func (r *MatchesRepo) Create(ctx context.Context, m domain.Match) (domain.Match, error) {
	var out domain.Match
	err := r.pool.QueryRow(ctx, `
		INSERT INTO matches (room_id, activity_id, matched_by_rule, likes_count, members_count)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (room_id, activity_id) DO NOTHING
		RETURNING id, room_id, activity_id, matched_by_rule, likes_count, members_count, created_at
	`, m.RoomID, m.ActivityID, m.MatchedByRule, m.LikesCount, m.MembersCount).
		Scan(&out.ID, &out.RoomID, &out.ActivityID, &out.MatchedByRule, &out.LikesCount, &out.MembersCount, &out.CreatedAt)
	if err != nil {
		if isNoRows(err) {
			// DO NOTHING hit; fetch existing
			existing, ok, err2 := r.GetByRoomActivity(ctx, m.RoomID, m.ActivityID)
			if err2 != nil {
				return domain.Match{}, err2
			}
			if !ok {
				return domain.Match{}, pgx.ErrNoRows
			}
			return existing, nil
		}
		return domain.Match{}, err
	}
	return out, nil
}

func (r *MatchesRepo) ListByRoom(ctx context.Context, roomID string, userID string) ([]domain.Match, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT m.id, m.room_id, m.activity_id, m.matched_by_rule, m.likes_count, m.members_count, m.created_at
		FROM matches m
		JOIN room_members rm ON rm.room_id = m.room_id
		WHERE m.room_id = $1 AND rm.user_id = $2 AND rm.status = 'active'
		ORDER BY m.created_at DESC
	`, roomID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Match
	for rows.Next() {
		var m domain.Match
		if err := rows.Scan(&m.ID, &m.RoomID, &m.ActivityID, &m.MatchedByRule, &m.LikesCount, &m.MembersCount, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *MatchesRepo) GetByIDForUser(ctx context.Context, matchID string, userID string) (domain.Match, error) {
	var m domain.Match
	err := r.pool.QueryRow(ctx, `
		SELECT m.id, m.room_id, m.activity_id, m.matched_by_rule, m.likes_count, m.members_count, m.created_at
		FROM matches m
		JOIN room_members rm ON rm.room_id = m.room_id
		WHERE m.id = $1 AND rm.user_id = $2 AND rm.status = 'active'
	`, matchID, userID).Scan(&m.ID, &m.RoomID, &m.ActivityID, &m.MatchedByRule, &m.LikesCount, &m.MembersCount, &m.CreatedAt)
	return m, err
}

