package model

import "time"

type Application struct {
	ID                    string     `json:"id"`
	UserID                string     `json:"user_id"`
	CompanyID             string     `json:"company_id"`
	RoleTitle             string     `json:"role_title"`
	JobURL                string     `json:"job_url"`
	Location              string     `json:"location"`
	WorkMode              string     `json:"work_mode"`
	Source                string     `json:"source"`
	Status                string     `json:"status"`
	AppliedAt             time.Time  `json:"applied_at"`
	LastCompanyResponseAt *time.Time `json:"last_company_response_at"`
	ArchivedAt            *time.Time `json:"archived_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}
