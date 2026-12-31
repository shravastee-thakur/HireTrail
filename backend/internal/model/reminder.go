package model

import "time"

type ReminderStatus string

const (
	ReminderPending    ReminderStatus = "PENDING"
	ReminderProcessing ReminderStatus = "PROCESSING"
	ReminderCompleted  ReminderStatus = "COMPLETED"
	ReminderFailed     ReminderStatus = "FAILED"
	ReminderCancelled  ReminderStatus = "CANCELLED"
)

type Reminder struct {
	ID            string         `json:"id"`
	UserID        string         `json:"user_id"`
	ApplicationID string         `json:"application_id"`
	Type          string         `json:"type"`
	DueAt         time.Time      `json:"due_at"`
	Status        ReminderStatus `json:"status"`
	Attempts      int            `json:"attempts"`
	LastError     *string        `json:"last_error"`
	CreatedAt     time.Time      `json:"created_at"`
	ProcessedAt   *time.Time     `json:"processed_at"`
}

type Notification struct {
	ID            string     `json:"id"`
	UserID        string     `json:"user_id"`
	ApplicationID *string    `json:"application_id"`
	ReminderID    *string    `json:"reminder_id"`
	Type          string     `json:"type"`
	Message       string     `json:"message"`
	ReadAt        *time.Time `json:"read_at"`
	CreatedAt     time.Time  `json:"created_at"`
}
