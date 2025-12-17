package services

import (
	"context"
	"fmt"

	"quester/internal/modules/notification/models"
	"quester/internal/shared/database"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TemplateService handles template business logic
type TemplateService struct {
	templateRepo TemplateRepository
	tm           database.TransactionManager
}

// NewTemplateService creates a new template service
func NewTemplateService(templateRepo TemplateRepository, tm database.TransactionManager) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
		tm:           tm,
	}
}

// Create creates a new template
func (s *TemplateService) Create(ctx context.Context, tenantID uuid.UUID, input *CreateTemplateInput) (*TemplateResponse, error) {
	template := &models.Template{
		TenantID:  tenantID,
		Name:      input.Name,
		Type:      models.NotificationType(input.Type),
		Channel:   models.NotificationChannel(input.Channel),
		Subject:   input.Subject,
		Title:     input.Title,
		Body:      input.Body,
		Icon:      input.Icon,
		Variables: input.Variables,
		IsActive:  true,
	}

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		if err := s.templateRepo.Create(ctx, template); err != nil {
			return fmt.Errorf("failed to create template: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	resp := ToTemplateResponse(template)
	return &resp, nil
}

// Update updates a template
func (s *TemplateService) Update(ctx context.Context, tenantID, templateID uuid.UUID, input *UpdateTemplateInput) (*TemplateResponse, error) {
	var template *models.Template

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		template, err = s.templateRepo.FindByID(ctx, tenantID, templateID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return models.ErrTemplateNotFound
			}
			return fmt.Errorf("failed to find template: %w", err)
		}

		// Apply updates
		if input.Name != nil {
			template.Name = *input.Name
		}
		if input.Type != nil {
			template.Type = models.NotificationType(*input.Type)
		}
		if input.Channel != nil {
			template.Channel = models.NotificationChannel(*input.Channel)
		}
		if input.Subject != nil {
			template.Subject = *input.Subject
		}
		if input.Title != nil {
			template.Title = *input.Title
		}
		if input.Body != nil {
			template.Body = *input.Body
		}
		if input.Icon != nil {
			template.Icon = *input.Icon
		}
		if input.Variables != nil {
			template.Variables = *input.Variables
		}
		if input.IsActive != nil {
			template.IsActive = *input.IsActive
		}

		if err := s.templateRepo.Update(ctx, tenantID, template); err != nil {
			return fmt.Errorf("failed to update template: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	resp := ToTemplateResponse(template)
	return &resp, nil
}

// List returns all templates for a tenant
func (s *TemplateService) List(ctx context.Context, tenantID uuid.UUID) ([]TemplateResponse, error) {
	templates, err := s.templateRepo.FindAll(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	return ToTemplateResponses(templates), nil
}

// GetByID returns a template by ID
func (s *TemplateService) GetByID(ctx context.Context, tenantID, templateID uuid.UUID) (*TemplateResponse, error) {
	template, err := s.templateRepo.FindByID(ctx, tenantID, templateID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrTemplateNotFound
		}
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	resp := ToTemplateResponse(template)
	return &resp, nil
}

// Delete soft-deletes a template
func (s *TemplateService) Delete(ctx context.Context, tenantID, templateID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		return s.templateRepo.Delete(ctx, tenantID, templateID)
	})
}
