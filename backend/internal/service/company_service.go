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

func (s *CompanyService) Update(ctx context.Context, id string, userID string, name string, careersURL string) error {
	company, err := s.repo.GetByIDAndUser(ctx, id, userID)
	if err != nil {
		return fmt.Errorf("failed to check company: %w", err)
	}
	if company == nil {
		return errors.New("company not found")
	}

	if name == "" {
		return errors.New("company name is required")
	}

	if err := s.repo.Update(ctx, id, userID, name, careersURL); err != nil {
		return fmt.Errorf("failed to update company: %w", err)
	}

	return nil
}

func (s *CompanyService) Delete(ctx context.Context, id string, userID string) error {
	company, err := s.repo.GetByIDAndUser(ctx, id, userID)
	if err != nil {
		return fmt.Errorf("failed to check company: %w", err)
	}
	if company == nil {
		return errors.New("company not found")
	}

	if err := s.repo.Delete(ctx, id, userID); err != nil {
		return fmt.Errorf("failed to delete company: %w", err)
	}

	return nil
}
