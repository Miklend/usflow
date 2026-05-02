package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/domain"
)

type UsersRepo struct {
	pool *pgxpool.Pool
}

func (r *UsersRepo) UpsertTelegramUser(ctx context.Context, telegramID int64, name string) (domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (telegram_id, name)
		VALUES ($1, $2)
		ON CONFLICT (telegram_id) DO UPDATE SET name = EXCLUDED.name
		RETURNING id, telegram_id, name, created_at, updated_at
	`, telegramID, name).Scan(&u.ID, &u.TelegramID, &u.Name, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *UsersRepo) GetByID(ctx context.Context, id string) (domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, telegram_id, name, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id).Scan(&u.ID, &u.TelegramID, &u.Name, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

