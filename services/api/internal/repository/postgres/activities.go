package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"usflow/services/api/internal/domain"
)

type ActivitiesRepo struct {
	pool *pgxpool.Pool
}

func (r *ActivitiesRepo) Create(ctx context.Context, a domain.Activity) (domain.Activity, error) {
	var out domain.Activity
	err := r.pool.QueryRow(ctx, `
		INSERT INTO activities (created_by, activity_group_id, title, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_by, activity_group_id, title, description, created_at, updated_at
	`, a.CreatedBy, a.ActivityGroupID, a.Title, a.Description).
		Scan(&out.ID, &out.CreatedBy, &out.ActivityGroupID, &out.Title, &out.Description, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func (r *ActivitiesRepo) ListByUser(ctx context.Context, userID string) ([]domain.Activity, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, created_by, activity_group_id, title, description, created_at, updated_at
		FROM activities
		WHERE created_by = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Activity
	for rows.Next() {
		var a domain.Activity
		if err := rows.Scan(&a.ID, &a.CreatedBy, &a.ActivityGroupID, &a.Title, &a.Description, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *ActivitiesRepo) GetByIDForUser(ctx context.Context, id string, userID string) (domain.Activity, error) {
	var a domain.Activity
	err := r.pool.QueryRow(ctx, `
		SELECT id, created_by, activity_group_id, title, description, created_at, updated_at
		FROM activities
		WHERE id = $1 AND created_by = $2
	`, id, userID).Scan(&a.ID, &a.CreatedBy, &a.ActivityGroupID, &a.Title, &a.Description, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func (r *ActivitiesRepo) Update(ctx context.Context, a domain.Activity) (domain.Activity, error) {
	var out domain.Activity
	err := r.pool.QueryRow(ctx, `
		UPDATE activities
		SET activity_group_id = $3, title = $4, description = $5
		WHERE id = $1 AND created_by = $2
		RETURNING id, created_by, activity_group_id, title, description, created_at, updated_at
	`, a.ID, a.CreatedBy, a.ActivityGroupID, a.Title, a.Description).
		Scan(&out.ID, &out.CreatedBy, &out.ActivityGroupID, &out.Title, &out.Description, &out.CreatedAt, &out.UpdatedAt)
	return out, err
}

func (r *ActivitiesRepo) Delete(ctx context.Context, id string, userID string) error {
	cmd, err := r.pool.Exec(ctx, `DELETE FROM activities WHERE id = $1 AND created_by = $2`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *ActivitiesRepo) ReplaceVisibility(ctx context.Context, activityID string, roomIDs []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM activity_room_visibility WHERE activity_id = $1`, activityID); err != nil {
		return err
	}
	for _, roomID := range roomIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO activity_room_visibility (activity_id, room_id, is_visible)
			VALUES ($1, $2, true)
			ON CONFLICT (activity_id, room_id) DO UPDATE SET is_visible = true
		`, activityID, roomID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *ActivitiesRepo) IsVisibleInRoom(ctx context.Context, activityID string, roomID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS(
		  SELECT 1 FROM activity_room_visibility
		  WHERE activity_id = $1 AND room_id = $2 AND is_visible = true
		)
	`, activityID, roomID).Scan(&ok)
	return ok, err
}

func (r *ActivitiesRepo) ListVisibleInRoom(ctx context.Context, roomID string, userID string) ([]domain.ActivityWithGroup, error) {
	// Membership is checked in usecase; still keep join on rooms visibility.
	rows, err := r.pool.Query(ctx, `
		SELECT
		  a.id, a.created_by, a.activity_group_id, a.title, a.description, a.created_at, a.updated_at,
		  ag.id, ag.user_id, ag.title, ag.created_at, ag.updated_at
		FROM activity_room_visibility arv
		JOIN activities a ON a.id = arv.activity_id
		LEFT JOIN activity_groups ag ON ag.id = a.activity_group_id
		WHERE arv.room_id = $1 AND arv.is_visible = true
		ORDER BY a.created_at DESC
	`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ActivityWithGroup
	for rows.Next() {
		var a domain.ActivityWithGroup
		var g domain.ActivityGroup
		var gID, gUserID, gTitle *string
		var gCreatedAt, gUpdatedAt *time.Time
		if err := rows.Scan(
			&a.ID, &a.CreatedBy, &a.ActivityGroupID, &a.Title, &a.Description, &a.CreatedAt, &a.UpdatedAt,
			&gID, &gUserID, &gTitle, &gCreatedAt, &gUpdatedAt,
		); err != nil {
			return nil, err
		}
		if gID != nil {
			g.ID = *gID
			if gUserID != nil {
				g.UserID = *gUserID
			}
			if gTitle != nil {
				g.Title = *gTitle
			}
			if gCreatedAt != nil {
				g.CreatedAt = *gCreatedAt
			}
			if gUpdatedAt != nil {
				g.UpdatedAt = *gUpdatedAt
			}
			a.Group = &g
		} else {
			a.Group = nil
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

