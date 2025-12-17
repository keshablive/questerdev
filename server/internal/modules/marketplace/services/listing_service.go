package services

import (
	"context"
	"encoding/json"
	"fmt"

	"quester/internal/modules/marketplace/models"
	"quester/internal/shared/database"
	"quester/internal/shared/events"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ListingService handles listing business logic
type ListingService struct {
	listingRepo ListingRepository
	eventBus    *events.EventBus
	tm          database.TransactionManager
}

// NewListingService creates a new listing service
func NewListingService(listingRepo ListingRepository, eventBus *events.EventBus, tm database.TransactionManager) *ListingService {
	return &ListingService{
		listingRepo: listingRepo,
		eventBus:    eventBus,
		tm:          tm,
	}
}

// Create creates a new listing
func (s *ListingService) Create(ctx context.Context, tenantID, userID uuid.UUID, input *CreateListingInput) (*ListingResponse, error) {
	var listing *models.Listing

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		images := ""
		if len(input.Images) > 0 {
			bytes, _ := json.Marshal(input.Images)
			images = string(bytes)
		}

		attributes := ""
		if len(input.Attributes) > 0 {
			bytes, _ := json.Marshal(input.Attributes)
			attributes = string(bytes)
		}

		listing = &models.Listing{
			TenantID:    tenantID,
			UserID:      userID,
			Title:       input.Title,
			Description: input.Description,
			Type:        input.Type,
			Category:    input.Category,
			Price:       input.Price,
			Latitude:    input.Latitude,
			Longitude:   input.Longitude,
			Address:     input.Address,
			Images:      images,
			Attributes:  attributes,
		}

		if err := s.listingRepo.Create(ctx, listing); err != nil {
			return fmt.Errorf("failed to create listing: %w", err)
		}

		// Publish event for XP
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventListingCreated, tenantID, map[string]interface{}{
				"user_id":    userID.String(),
				"listing_id": listing.ID.String(),
				"title":      input.Title,
				"type":       input.Type,
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(listing), nil
}

// GetByID returns a listing by ID
func (s *ListingService) GetByID(ctx context.Context, tenantID, listingID uuid.UUID) (*ListingResponse, error) {
	listing, err := s.listingRepo.FindByID(ctx, tenantID, listingID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrListingNotFound
		}
		return nil, err
	}

	return s.toResponse(listing), nil
}

// List returns listings
func (s *ListingService) List(ctx context.Context, tenantID uuid.UUID, listingType, category string, page, pageSize int) ([]ListingResponse, int64, error) {
	listings, total, err := s.listingRepo.List(ctx, tenantID, listingType, category, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]ListingResponse, len(listings))
	for i, l := range listings {
		responses[i] = *s.toResponse(&l)
	}

	return responses, total, nil
}

// SearchNearby searches listings near a location
func (s *ListingService) SearchNearby(ctx context.Context, tenantID uuid.UUID, input *NearbySearchInput, page, pageSize int) ([]ListingResponse, int64, error) {
	listings, total, err := s.listingRepo.SearchNearby(ctx, tenantID, input.Latitude, input.Longitude, input.RadiusKm, input.Type, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]ListingResponse, len(listings))
	for i, l := range listings {
		responses[i] = *s.toResponse(&l)
	}

	return responses, total, nil
}

// Update updates a listing
func (s *ListingService) Update(ctx context.Context, tenantID, listingID, userID uuid.UUID, input *UpdateListingInput) (*ListingResponse, error) {
	var listing *models.Listing

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		listing, err = s.listingRepo.FindByID(ctx, tenantID, listingID)
		if err != nil {
			return models.ErrListingNotFound
		}

		if listing.UserID != userID {
			return fmt.Errorf("unauthorized")
		}

		if input.Title != nil {
			listing.Title = *input.Title
		}
		if input.Description != nil {
			listing.Description = *input.Description
		}
		if input.Category != nil {
			listing.Category = *input.Category
		}
		if input.Price != nil {
			listing.Price = *input.Price
		}
		if input.Latitude != nil {
			listing.Latitude = *input.Latitude
		}
		if input.Longitude != nil {
			listing.Longitude = *input.Longitude
		}
		if input.Address != nil {
			listing.Address = *input.Address
		}
		if input.IsActive != nil {
			listing.IsActive = *input.IsActive
		}
		if input.Images != nil {
			bytes, _ := json.Marshal(input.Images)
			listing.Images = string(bytes)
		}
		if input.Attributes != nil {
			bytes, _ := json.Marshal(input.Attributes)
			listing.Attributes = string(bytes)
		}

		if err := s.listingRepo.Update(ctx, tenantID, listing); err != nil {
			return fmt.Errorf("failed to update listing: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(listing), nil
}

// Delete deletes a listing
func (s *ListingService) Delete(ctx context.Context, tenantID, listingID, userID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		listing, err := s.listingRepo.FindByID(ctx, tenantID, listingID)
		if err != nil {
			return models.ErrListingNotFound
		}

		if listing.UserID != userID {
			return fmt.Errorf("unauthorized")
		}

		return s.listingRepo.Delete(ctx, tenantID, listingID)
	})
}

func (s *ListingService) toResponse(listing *models.Listing) *ListingResponse {
	var images []string
	if listing.Images != "" {
		json.Unmarshal([]byte(listing.Images), &images)
	}

	var attributes map[string]string
	if listing.Attributes != "" {
		json.Unmarshal([]byte(listing.Attributes), &attributes)
	}

	return &ListingResponse{
		ID:          listing.ID,
		UserID:      listing.UserID,
		Title:       listing.Title,
		Description: listing.Description,
		Type:        listing.Type,
		Category:    listing.Category,
		Price:       listing.Price,
		Latitude:    listing.Latitude,
		Longitude:   listing.Longitude,
		Address:     listing.Address,
		Images:      images,
		Attributes:  attributes,
		IsActive:    listing.IsActive,
		CreatedAt:   listing.CreatedAt,
	}
}
