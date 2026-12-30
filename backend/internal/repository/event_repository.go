package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(pool *pgxpool.Pool) *EventRepository {
	return &EventRepository{pool: pool}
}

func (r *EventRepository) Create(ctx context.Context, event *model.ApplicationEvent) error {
	query := `
		INSERT INTO application_events(application_id, user_id, type, actor, from_status, to_status, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, occurred_at, created_at
	`
	err := r.pool.QueryRow(ctx, query, event.ApplicationID, event.UserID, event.Type, event.Actor, event.FromStatus, event.ToStatus, event.Note).Scan(&event.ID, &event.OccurredAt, &event.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	return nil
}

func (r *EventRepository) ListByApplication(ctx context.Context, applicationID string) ([]model.ApplicationEvent, error) {
	query := `
		SELECT id, application_id, user_id, type, actor, from_status, to_status, note, occurred_at, created_at
		FROM application_events
		WHERE application_id = $1
		ORDER BY occurred_at ASC
	`

	rows, err := r.pool.Query(ctx, query, applicationID)
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}
	defer rows.Close()

	events := []model.ApplicationEvent{}
	for rows.Next() {
		var e model.ApplicationEvent
		err := rows.Scan(
			&e.ID, &e.ApplicationID, &e.UserID, &e.Type, &e.Actor,
			&e.FromStatus, &e.ToStatus, &e.Note, &e.OccurredAt, &e.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating events: %w", err)
	}

	return events, nil
}

