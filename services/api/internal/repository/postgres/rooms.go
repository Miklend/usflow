package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/domain"
)

type RoomsRepo struct {
	pool *pgxpool.Pool
}

func (r *RoomsRepo) CreateRoom(ctx context.Context, room domain.Room) (domain.Room, error) {
	var out domain.Room
	err := r.pool.QueryRow(ctx, `
		INSERT INTO rooms (title, type, created_by, max_members)
		VALUES ($1, $2, $3, $4)
		RETURNING id, title, type, created_by, max_members, created_at, updated_at
	`, room.Title, room.Type, room.CreatedBy, room.MaxMembers).
		Scan(&out.ID, &out.Title, &out.Type, &out.CreatedBy, &out.MaxMembers, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func (r *RoomsRepo) AddRoomMember(ctx context.Context, rm domain.RoomMember) (domain.RoomMember, error) {
	var out domain.RoomMember
	err := r.pool.QueryRow(ctx, `
		INSERT INTO room_members (room_id, user_id, role, status)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (room_id, user_id) DO UPDATE SET status = EXCLUDED.status, role = EXCLUDED.role
		RETURNING id, room_id, user_id, role, status, created_at
	`, rm.RoomID, rm.UserID, rm.Role, rm.Status).
		Scan(&out.ID, &out.RoomID, &out.UserID, &out.Role, &out.Status, &out.CreatedAt)
	return out, err
}

func (r *RoomsRepo) GetRoomForUser(ctx context.Context, roomID string, userID string) (domain.Room, error) {
	var out domain.Room
	err := r.pool.QueryRow(ctx, `
		SELECT ro.id, ro.title, ro.type, ro.created_by, ro.max_members, ro.created_at, ro.updated_at
		FROM rooms ro
		JOIN room_members rm ON rm.room_id = ro.id
		WHERE ro.id = $1 AND rm.user_id = $2 AND rm.status = 'active'
	`, roomID, userID).Scan(&out.ID, &out.Title, &out.Type, &out.CreatedBy, &out.MaxMembers, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func (r *RoomsRepo) ListRoomsForUser(ctx context.Context, userID string) ([]domain.Room, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT ro.id, ro.title, ro.type, ro.created_by, ro.max_members, ro.created_at, ro.updated_at
		FROM rooms ro
		JOIN room_members rm ON rm.room_id = ro.id
		WHERE rm.user_id = $1 AND rm.status = 'active'
		ORDER BY ro.created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Room
	for rows.Next() {
		var r0 domain.Room
		if err := rows.Scan(&r0.ID, &r0.Title, &r0.Type, &r0.CreatedBy, &r0.MaxMembers, &r0.CreatedAt, &r0.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r0)
	}
	return out, rows.Err()
}

func (r *RoomsRepo) ListRoomMembers(ctx context.Context, roomID string) ([]domain.RoomMemberUser, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT rm.id, rm.room_id, rm.user_id, rm.role, rm.status, rm.created_at,
		       u.name, u.telegram_id
		FROM room_members rm
		JOIN users u ON u.id = rm.user_id
		WHERE rm.room_id = $1
		ORDER BY rm.created_at ASC
	`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.RoomMemberUser
	for rows.Next() {
		var m domain.RoomMemberUser
		if err := rows.Scan(&m.ID, &m.RoomID, &m.UserID, &m.Role, &m.Status, &m.CreatedAt, &m.UserName, &m.UserTelegramID); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *RoomsRepo) CountActiveRoomMembers(ctx context.Context, roomID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM room_members WHERE room_id = $1 AND status = 'active'
	`, roomID).Scan(&n)
	return n, err
}

func (r *RoomsRepo) IsUserActiveMember(ctx context.Context, roomID string, userID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(
		  SELECT 1 FROM room_members WHERE room_id = $1 AND user_id = $2 AND status = 'active'
		)
	`, roomID, userID).Scan(&ok)
	return ok, err
}

