package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
)

type ApplicationRepository struct {
	pool *pgxpool.Pool
}

type ListFilter struct {
	Status    string
	CompanyID string
	Page      int
	Limit     int
	SortBy    string
	Order     string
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

func (r *ApplicationRepository) HasActiveDuplicate(ctx context.Context, userID string, companyID string, roleTitle string) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1 FROM applications
			WHERE user_id = $1::uuid
			AND company_id = $2::uuid
			AND LOWER(role_title) = LOWER($3)
		)
	`
	var exists bool
	err := r.pool.QueryRow(ctx, query, userID, companyID, roleTitle).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check for duplicate application: %w", err)
	}
	return exists, nil
}

func (r *ApplicationRepository) GetByIDAndUser(ctx context.Context, id string, userID string) (*model.Application, error) {
	query := `
		SELECT id, user_id, company_id, role_title, job_url, location, work_mode, source, status, applied_at, last_company_response_at, archived_at, created_at, updated_at
		FROM applications
		WHERE id = $1 AND user_id = $2
	`

	app := &model.Application{}
	err := r.pool.QueryRow(ctx, query, id, userID).Scan(
		&app.ID, &app.UserID, &app.CompanyID, &app.RoleTitle, &app.JobURL,
		&app.Location, &app.WorkMode, &app.Source, &app.Status, &app.AppliedAt,
		&app.LastCompanyResponseAt, &app.ArchivedAt, &app.CreatedAt, &app.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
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

func (r *ApplicationRepository) ListFiltered(ctx context.Context, userID string, filter ListFilter) ([]model.Application, int, error) {
	// Build the WHERE clause dynamically
	args := []any{userID}
	whereClauses := []string{"user_id = $1"}
	argCount := 1

	if filter.Status != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("status = $%d", argCount))
		args = append(args, filter.Status)
	}

	if filter.CompanyID != "" {
		argCount++
		whereClauses = append(whereClauses, fmt.Sprintf("company_id = $%d", argCount))
		args = append(args, filter.CompanyID)
	}

	whereSQL := strings.Join(whereClauses, " AND ")

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM applications WHERE %s", whereSQL)
	var total int
	err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count applications: %w", err)
	}

	// Sorting
	allowedSorts := map[string]bool{
		"applied_at": true,
		"created_at": true,
		"status":     true,
	}
	sortBy := "applied_at"
	if allowedSorts[filter.SortBy] {
		sortBy = filter.SortBy
	}

	order := "DESC"
	if filter.Order == "asc" {
		order = "ASC"
	}

	// Pagination
	offset := (filter.Page - 1) * filter.Limit

	query := fmt.Sprintf(`
		SELECT id, user_id, company_id, role_title, job_url, location, work_mode, source, status, applied_at, last_company_response_at, archived_at, created_at, updated_at
		FROM applications
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, sortBy, order, argCount+1, argCount+2)

	args = append(args, filter.Limit, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list applications: %w", err)
	}
	defer rows.Close()

	apps := []model.Application{}
	for rows.Next() {
		var a model.Application
		err := rows.Scan(
			&a.ID, &a.UserID, &a.CompanyID, &a.RoleTitle, &a.JobURL,
			&a.Location, &a.WorkMode, &a.Source, &a.Status, &a.AppliedAt,
			&a.LastCompanyResponseAt, &a.ArchivedAt, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("failed to scan application: %w", err)
		}
		apps = append(apps, a)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("error iterating applications: %w", err)
	}

	return apps, total, nil
}

func (r *ApplicationRepository) UpdateStatus(ctx context.Context, id string, userID string, newStatus string) error {
	query := `
		UPDATE applications
		SET status = $1, updated_at = NOW()
		WHERE id = $2 AND user_id = $3
	`
	result, err := r.pool.Exec(ctx, query, newStatus, id, userID)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("application not found")
	}

	return nil
}

func (r *ApplicationRepository) Update(ctx context.Context, id string, userID string, roleTitle string, jobURL string, location string, workMode string, source string) error {
	query := `
		UPDATE applications
		SET role_title = $1, job_url = $2, location = $3, work_mode = $4, source = $5, updated_at = NOW()
		WHERE id = $6 AND user_id = $7
	`
	result, err := r.pool.Exec(ctx, query, roleTitle, jobURL, location, workMode, source, id, userID)
	if err != nil {
		return fmt.Errorf("failed to update application: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("application not found")
	}

	return nil
}

func (r *ApplicationRepository) Delete(ctx context.Context, id string, userID string) error {
	query := `
		DELETE FROM applications
		WHERE id = $1 AND user_id = $2
	`
	result, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete application: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("application not found")
	}

	return nil
}

func (r *ApplicationRepository) UpdateStatusWithEvent(ctx context.Context, appID string, userID string, fromStatus string, toStatus string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	updateQuery := `
		UPDATE applications
		SET status = $1, updated_at = NOW()
		WHERE id = $2 AND user_id = $3
	`

	results, err := tx.Exec(ctx, updateQuery, toStatus, appID, userID)
	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	if results.RowsAffected() == 0 {
		return fmt.Errorf("application not found")
	}

	// Insert the event
	eventQuery := `
		INSERT INTO application_events (application_id, user_id, type, actor, from_status, to_status)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = tx.Exec(ctx, eventQuery,
		appID, userID, string(model.EventStatusChange), string(model.ActorUser), fromStatus, toStatus,
	)
	if err != nil {
		return fmt.Errorf("failed to insert event: %w", err)
	}

	// Commit the transaction
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
