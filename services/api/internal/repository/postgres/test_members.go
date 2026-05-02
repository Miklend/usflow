package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/domain"
)

type TestMembersRepo struct {
	pool *pgxpool.Pool
}

func (r *TestMembersRepo) Create(ctx context.Context, tm domain.TestMember) (domain.TestMember, error) {
	var out domain.TestMember
	err := r.pool.QueryRow(ctx, `
		INSERT INTO test_members (room_id, name, created_by)
		VALUES ($1, $2, $3)
		RETURNING id, room_id, name, created_by, created_at
	`, tm.RoomID, tm.Name, tm.CreatedBy).Scan(&out.ID, &out.RoomID, &out.Name, &out.CreatedBy, &out.CreatedAt)
	return out, err
}

func (r *TestMembersRepo) ListByRoom(ctx context.Context, roomID string) ([]domain.TestMember, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, room_id, name, created_by, created_at
		FROM test_members
		WHERE room_id = $1
		ORDER BY created_at ASC
	`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.TestMember
	for rows.Next() {
		var tm domain.TestMember
		if err := rows.Scan(&tm.ID, &tm.RoomID, &tm.Name, &tm.CreatedBy, &tm.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, tm)
	}
	return out, rows.Err()
}

func (r *TestMembersRepo) GetByID(ctx context.Context, testMemberID string) (domain.TestMember, error) {
	var tm domain.TestMember
	err := r.pool.QueryRow(ctx, `
		SELECT id, room_id, name, created_by, created_at
		FROM test_members
		WHERE id = $1
	`, testMemberID).Scan(&tm.ID, &tm.RoomID, &tm.Name, &tm.CreatedBy, &tm.CreatedAt)
	return tm, err
}

func (r *TestMembersRepo) DeleteForUser(ctx context.Context, testMemberID string, userID string) error {
	cmd, err := r.pool.Exec(ctx, `
		DELETE FROM test_members
		WHERE id = $1 AND created_by = $2
	`, testMemberID, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
