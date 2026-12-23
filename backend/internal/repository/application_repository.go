package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
)

type ApplicationRepository struct {
	pool *pgxpool.Pool
}

func NewApplicationRepository(pool *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{pool: pool}
}

func (r *ApplicationRepository) Create(ctx context.Context, app *model.Application) error {
	query := `
		INSERT INTO applications (user_id, company_id, role_title, job_url, location, work_mode, source, status)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8)
		RETURNING id, applied_at, created_at, updated_at
	`

	err := r.pool.QueryRow(ctx, query,
		app.UserID,
		app.CompanyID,
		app.RoleTitle,
		app.JobURL,
		app.Location,
		app.WorkMode,
		app.Source,
		app.Status,
	).Scan(&app.ID, &app.AppliedAt, &app.CreatedAt, &app.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	return nil
}

func (r *ApplicationRepository) GetByID(ctx context.Context, id string) (*model.Application, error) {
	query := `
		SELECT id, user_id, company_id, role_title, job_url, location, work_mode, source, status, applied_at, last_company_response_at, archived_at, created_at, updated_at
		FROM applications
		WHERE id = $1::uuid
	`

	app := &model.Application{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&app.ID,
		&app.UserID,
		&app.CompanyID,
		&app.RoleTitle,
		&app.JobURL,
		&app.Location,
		&app.WorkMode,
		&app.Source,
		&app.Status,
		&app.AppliedAt,
		&app.LastCompanyResponseAt,
		&app.ArchivedAt,
		&app.CreatedAt,
		&app.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	return app, nil
}

func (r *ApplicationRepository) ListByUser(ctx context.Context, userID string) ([]model.Application, error) {
	query := `
		SELECT id, user_id, company_id, role_title, job_url, location, work_mode, source, status, applied_at, last_company_response_at, archived_at, created_at, updated_at
		FROM applications
		WHERE user_id = $1::uuid AND archived_at IS NULL
		ORDER BY applied_at DESC
	`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list applications: %w", err)
	}
	defer rows.Close()

	apps := []model.Application{}
	for rows.Next() {
		var a model.Application
		err := rows.Scan(
			&a.ID,
			&a.UserID,
			&a.CompanyID,
			&a.RoleTitle,
			&a.JobURL,
			&a.Location,
			&a.WorkMode,
			&a.Source,
			&a.Status,
			&a.AppliedAt,
			&a.LastCompanyResponseAt,
			&a.ArchivedAt,
			&a.CreatedAt,
			&a.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan application: %w", err)
		}
		apps = append(apps, a)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating applications: %w", err)
	}

	return apps, nil
}
