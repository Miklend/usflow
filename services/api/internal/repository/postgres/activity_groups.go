package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/domain"
)

type ActivityGroupsRepo struct {
	pool *pgxpool.Pool
}

func (r *ActivityGroupsRepo) Create(ctx context.Context, g domain.ActivityGroup) (domain.ActivityGroup, error) {
	var out domain.ActivityGroup
	err := r.pool.QueryRow(ctx, `
		INSERT INTO activity_groups (user_id, title)
		VALUES ($1, $2)
		RETURNING id, user_id, title, created_at, updated_at
	`, g.UserID, g.Title).Scan(&out.ID, &out.UserID, &out.Title, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func (r *ActivityGroupsRepo) EnsureDefault(ctx context.Context, userID string, title string) (domain.ActivityGroup, error) {
	var out domain.ActivityGroup
	err := r.pool.QueryRow(ctx, `
		INSERT INTO activity_groups (user_id, title)
		VALUES ($1, $2)
		ON CONFLICT (user_id, title) DO UPDATE SET title = EXCLUDED.title
		RETURNING id, user_id, title, created_at, updated_at
	`, userID, title).Scan(&out.ID, &out.UserID, &out.Title, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func (r *ActivityGroupsRepo) ListByUser(ctx context.Context, userID string) ([]domain.ActivityGroup, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, title, created_at, updated_at
		FROM activity_groups
		WHERE user_id = $1
		ORDER BY title ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ActivityGroup
	for rows.Next() {
		var g domain.ActivityGroup
		if err := rows.Scan(&g.ID, &g.UserID, &g.Title, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *ActivityGroupsRepo) GetByIDForUser(ctx context.Context, id string, userID string) (domain.ActivityGroup, error) {
	var g domain.ActivityGroup
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, title, created_at, updated_at
		FROM activity_groups
		WHERE id = $1 AND user_id = $2
	`, id, userID).Scan(&g.ID, &g.UserID, &g.Title, &g.CreatedAt, &g.UpdatedAt)
	return g, err
}

func (r *ActivityGroupsRepo) UpdateTitle(ctx context.Context, id string, userID string, title string) (domain.ActivityGroup, error) {
	var g domain.ActivityGroup
	err := r.pool.QueryRow(ctx, `
		UPDATE activity_groups
		SET title = $3
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, title, created_at, updated_at
	`, id, userID, title).Scan(&g.ID, &g.UserID, &g.Title, &g.CreatedAt, &g.UpdatedAt)
	return g, err
}

func (r *ActivityGroupsRepo) Delete(ctx context.Context, id string, userID string) error {
	cmd, err := r.pool.Exec(ctx, `
		DELETE FROM activity_groups WHERE id = $1 AND user_id = $2
	`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

var _ = pgx.ErrNoRows

