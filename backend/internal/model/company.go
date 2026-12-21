package model

import "time"

type Company struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	Name       string    `json:"name"`
	CareersURL string    `json:"careers_url"`
	CreatedAt  time.Time `json:"created_at"`
}
