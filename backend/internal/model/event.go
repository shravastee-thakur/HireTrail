package model

import "time"

type EventActor string
type EventType string

const (
	ActorUser    EventActor = "USER"
	ActorCompany EventActor = "COMPANY"
	ActorSystem  EventActor = "SYSTEM"
)

const (
	EventStatusChange EventType = "STATUS_CHANGE"
	EventNote         EventType = "NOTE"
)

type ApplicationEvent struct {
	ID            string     `json:"id"`
	ApplicationID string     `json:"application_id"`
	UserID        string     `json:"user_id"`
	Type          EventType  `json:"type"`
	Actor         EventActor `json:"actor"`
	FromStatus    *string    `json:"from_status"`
	ToStatus      *string    `json:"to_status"`
	Note          *string    `json:"note"`
	OccurredAt    time.Time  `json:"occurred_at"`
	CreatedAt     time.Time  `json:"created_at"`
}
