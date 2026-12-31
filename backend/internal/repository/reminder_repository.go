package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
)

type ReminderRepository struct {
	pool *pgxpool.Pool
}

func NewReminderRepository(pool *pgxpool.Pool) *ReminderRepository {
	return &ReminderRepository{pool: pool}
}

func (r *ReminderRepository) Create(ctx context.Context, reminder *model.Reminder) error {
	query := `
		INSERT INTO remainders (user_id, application_id, type, due_at, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`

	err := r.pool.QueryRow(ctx, query, reminder.UserID,
		reminder.ApplicationID,
		reminder.Type,
		reminder.DueAt,
		reminder.Status).Scan(&reminder.ID, &reminder.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create reminder: %w", err)
	}

	return nil
}

func (r *ReminderRepository) GetDueReminders(ctx context.Context, limit int) ([]model.Reminder, error) {
	query := `
		SELECT id, user_id, application_id, type, due_at, status, attempts, last_error, created_at, processed_at
		FROM reminders
		WHERE status = $1 AND due_at <= NOW()
		ORDER BY due_at ASC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, string(model.ReminderPending), limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get due reminders: %w", err)
	}
	defer rows.Close()

	reminders := []model.Reminder{}
	for rows.Next() {
		var rem model.Reminder
		err := rows.Scan(
			&rem.ID, &rem.UserID, &rem.ApplicationID, &rem.Type, &rem.DueAt,
			&rem.Status, &rem.Attempts, &rem.LastError, &rem.CreatedAt, &rem.ProcessedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan reminder: %w", err)
		}
		reminders = append(reminders, rem)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating reminders: %w", err)
	}

	return reminders, nil
}

func (r *ReminderRepository) MarkCompleted(ctx context.Context, id string) error {
	query := `
		UPDATE reminders
		SET status = $1, processed_at = NOW()
		WHERE id = $2
	`
	_, err := r.pool.Exec(ctx, query, string(model.ReminderCompleted), id)
	if err != nil {
		return fmt.Errorf("failed to mark reminder completed: %w", err)
	}
	return nil
}

func (r *ReminderRepository) MarkFailed(ctx context.Context, id string, errMsg string) error {
	query := `
		UPDATE reminders
		SET status = $1, attempts = attempts + 1, last_error = $2
		WHERE id = $3
	`
	_, err := r.pool.Exec(ctx, query, string(model.ReminderFailed), errMsg, id)
	if err != nil {
		return fmt.Errorf("failed to mark reminder failed: %w", err)
	}
	return nil
}

func (r *ReminderRepository) CancelByApplication(ctx context.Context, applicationID string) error {
	query := `
		UPDATE reminders
		SET status = $1
		WHERE application_id = $2 AND status = $3
	`
	_, err := r.pool.Exec(ctx, query, string(model.ReminderCancelled), applicationID, string(model.ReminderPending))
	if err != nil {
		return fmt.Errorf("failed to cancel reminders: %w", err)
	}
	return nil
}
