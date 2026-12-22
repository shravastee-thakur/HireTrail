package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
	"github.com/shravastee-thakur/hireTrail/backend/internal/repository"
)

type CompanyService struct {
	repo *repository.CompanyRepository
}

func NewCompanyService(repo *repository.CompanyRepository) *CompanyService {
	return &CompanyService{repo: repo}
}

func (s *CompanyService) Create(ctx context.Context, company *model.Company) error {
	if company.Name == "" {
		return errors.New("company name is required")
	}

	if err := s.repo.Create(ctx, company); err != nil {
		return fmt.Errorf("failed to create company: %w", err)
	}

	return nil
}
