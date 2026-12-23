package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
)

type CompanyRepository struct {
	pool *pgxpool.Pool
}

func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

func (r *CompanyRepository) Create(ctx context.Context, company *model.Company) error {
	query := `
		INSERT INTO companies (user_id, name, careers_url)
		VALUES ($1::uuid, $2, $3)
		RETURNING id, created_at
	`

	err := r.pool.QueryRow(ctx, query,
		company.UserID,
		company.Name,
		company.CareersURL).Scan(&company.ID, &company.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create company: %w", err)
	}

	return nil
}

func (r *CompanyRepository) GetById(ctx context.Context, id string) (*model.Company, error) {
	query := `
		SELECT id, user_id, name, careers_url, created_at
		FROM companies
		WHERE id = $1::uuid
	`

	company := &model.Company{}
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&company.ID,
		&company.UserID,
		&company.Name,
		&company.CareersURL,
		&company.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get company: %w", err)
	}

	return company, nil
}

func (r *CompanyRepository) ListByUser(ctx context.Context, userId string) ([]model.Company, error) {
	query := `
		SELECT id, user_id, name, careers_url, created_at
		FROM companies
		WHERE user_id = $1::uuid
		ORDER BY created_at DESC 
	`

	rows, err := r.pool.Query(ctx, query, userId)
	if err != nil {
		return nil, fmt.Errorf("failed to list companies: %w", err)
	}
	defer rows.Close()

	companies := []model.Company{}
	for rows.Next() {
		var c model.Company
		err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.CareersURL, &c.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan company: %w", err)
		}
		companies = append(companies, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating companies: %w", err)
	}

	return companies, nil
}
