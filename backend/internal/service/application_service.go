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

func (s *ApplicationService) GetByIDAndUser(ctx context.Context, id string, userID string) (*model.Application, error) {
	return s.appRepo.GetByIDAndUser(ctx, id, userID)
}

func (s *ApplicationService) ListByUser(ctx context.Context, userID string) ([]model.Application, error) {
	return s.appRepo.ListByUser(ctx, userID)
}

func (s *ApplicationService) UpdateStatus(ctx context.Context, appID string, userID string, newStatus model.ApplicationStatus) error {
	app, err := s.appRepo.GetByIDAndUser(ctx, appID, userID)
	if err != nil {
		return fmt.Errorf("failed to get application: %w", err)
	}
	if app == nil {
		return errors.New("application not found")
	}

	currentStatus := model.ApplicationStatus(app.Status)

	if !model.CanTransition(currentStatus, newStatus) {
		return fmt.Errorf("cannot transition from %s to %s", currentStatus, newStatus)
	}

	if err := s.appRepo.UpdateStatus(ctx, appID, userID, string(newStatus)); err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	return nil
}

func (s *ApplicationService) ListFiltered(ctx context.Context, userID string, filter repository.ListFilter) ([]model.Application, int, error) {
	return s.appRepo.ListFiltered(ctx, userID, filter)
}

func (s *ApplicationService) Update(ctx context.Context, id string, userID string, roleTitle string, jobURL string, location string, workMode string, source string) error {
	app, err := s.appRepo.GetByIDAndUser(ctx, id, userID)
	if err != nil {
		return fmt.Errorf("failed to check application: %w", err)
	}
	if app == nil {
		return errors.New("application not found")
	}

	if roleTitle == "" {
		return errors.New("role title is required")
	}

	if err := s.appRepo.Update(ctx, id, userID, roleTitle, jobURL, location, workMode, source); err != nil {
		return fmt.Errorf("failed to update application: %w", err)
	}

	return nil
}

func (s *ApplicationService) Delete(ctx context.Context, id string, userID string) error {
	app, err := s.appRepo.GetByIDAndUser(ctx, id, userID)
	if err != nil {
		return fmt.Errorf("failed to check application: %w", err)
	}
	if app == nil {
		return errors.New("application not found")
	}

	if err := s.appRepo.Delete(ctx, id, userID); err != nil {
		return fmt.Errorf("failed to delete application: %w", err)
	}

	return nil
}
