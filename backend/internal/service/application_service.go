package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/shravastee-thakur/hireTrail/backend/internal/model"
	"github.com/shravastee-thakur/hireTrail/backend/internal/repository"
)

type ApplicationService struct {
	appRepo     *repository.ApplicationRepository
	companyRepo *repository.CompanyRepository
}

func NewApplicationService(appRepo *repository.ApplicationRepository, companyRepo *repository.CompanyRepository) *ApplicationService {
	return &ApplicationService{appRepo: appRepo, companyRepo: companyRepo}
}

func (s *ApplicationService) Create(ctx context.Context, app *model.Application) error {
	company, err := s.companyRepo.GetById(ctx, app.CompanyID)
	if err != nil {
		return fmt.Errorf("failed to check company: %w", err)
	}
	if company == nil {
		return errors.New("company not found")
	}
	if company.UserID != app.UserID {
		return errors.New("company does not belong to this user")
	}

	if app.Status == "" {
		app.Status = "APPLIED"
	}

	if err := s.appRepo.Create(ctx, app); err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	return nil
}

func (s *ApplicationService) GetByID(ctx context.Context, id string) (*model.Application, error) {
	return s.appRepo.GetByID(ctx, id)
}

func (s *ApplicationService) ListByUser(ctx context.Context, userID string) ([]model.Application, error) {
	return s.appRepo.ListByUser(ctx, userID)
}
