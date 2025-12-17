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

// ProductService handles product business logic
type ProductService struct {
	productRepo ProductRepository
	eventBus    *events.EventBus
	tm          database.TransactionManager
}

// NewProductService creates a new product service
func NewProductService(productRepo ProductRepository, eventBus *events.EventBus, tm database.TransactionManager) *ProductService {
	return &ProductService{
		productRepo: productRepo,
		eventBus:    eventBus,
		tm:          tm,
	}
}

// Create creates a new product (seller only)
func (s *ProductService) Create(ctx context.Context, tenantID, sellerID uuid.UUID, input *CreateProductInput) (*ProductResponse, error) {
	var product *models.Product

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		images := ""
		if len(input.Images) > 0 {
			bytes, _ := json.Marshal(input.Images)
			images = string(bytes)
		}

		product = &models.Product{
			TenantID:    tenantID,
			SellerID:    sellerID,
			Title:       input.Title,
			Description: input.Description,
			ProductType: models.ProductType(input.ProductType),
			Price:       input.Price,
			Category:    input.Category,
			Images:      images,
			Stock:       input.Stock,
			DownloadURL: input.DownloadURL,
		}

		if err := s.productRepo.Create(ctx, product); err != nil {
			return fmt.Errorf("failed to create product: %w", err)
		}

		// Publish event for XP
		if s.eventBus != nil {
			s.eventBus.Publish(ctx, events.EventProductListed, tenantID, map[string]interface{}{
				"user_id":    sellerID.String(),
				"product_id": product.ID.String(),
				"title":      input.Title,
			})
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(product), nil
}

// GetByID returns a product by ID
func (s *ProductService) GetByID(ctx context.Context, tenantID, productID uuid.UUID) (*ProductResponse, error) {
	product, err := s.productRepo.FindByID(ctx, tenantID, productID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, models.ErrProductNotFound
		}
		return nil, err
	}

	return s.toResponse(product), nil
}

// List returns products
func (s *ProductService) List(ctx context.Context, tenantID uuid.UUID, category string, page, pageSize int) ([]ProductResponse, int64, error) {
	products, total, err := s.productRepo.List(ctx, tenantID, category, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]ProductResponse, len(products))
	for i, p := range products {
		responses[i] = *s.toResponse(&p)
	}

	return responses, total, nil
}

// Search searches products
func (s *ProductService) Search(ctx context.Context, tenantID uuid.UUID, query string, page, pageSize int) ([]ProductResponse, int64, error) {
	products, total, err := s.productRepo.Search(ctx, tenantID, query, page, pageSize)
	if err != nil {
		return nil, 0, err
	}

	responses := make([]ProductResponse, len(products))
	for i, p := range products {
		responses[i] = *s.toResponse(&p)
	}

	return responses, total, nil
}

// Update updates a product
func (s *ProductService) Update(ctx context.Context, tenantID, productID, sellerID uuid.UUID, input *UpdateProductInput) (*ProductResponse, error) {
	var product *models.Product

	err := s.tm.Do(ctx, func(ctx context.Context) error {
		var err error
		product, err = s.productRepo.FindByID(ctx, tenantID, productID)
		if err != nil {
			return models.ErrProductNotFound
		}

		if product.SellerID != sellerID {
			return fmt.Errorf("unauthorized")
		}

		if input.Title != nil {
			product.Title = *input.Title
		}
		if input.Description != nil {
			product.Description = *input.Description
		}
		if input.Price != nil {
			product.Price = *input.Price
		}
		if input.Category != nil {
			product.Category = *input.Category
		}
		if input.Stock != nil {
			product.Stock = *input.Stock
		}
		if input.DownloadURL != nil {
			product.DownloadURL = *input.DownloadURL
		}
		if input.IsActive != nil {
			product.IsActive = *input.IsActive
		}
		if input.Images != nil {
			bytes, _ := json.Marshal(input.Images)
			product.Images = string(bytes)
		}

		if err := s.productRepo.Update(ctx, tenantID, product); err != nil {
			return fmt.Errorf("failed to update product: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.toResponse(product), nil
}

// Delete deletes a product
func (s *ProductService) Delete(ctx context.Context, tenantID, productID, sellerID uuid.UUID) error {
	return s.tm.Do(ctx, func(ctx context.Context) error {
		product, err := s.productRepo.FindByID(ctx, tenantID, productID)
		if err != nil {
			return models.ErrProductNotFound
		}

		if product.SellerID != sellerID {
			return fmt.Errorf("unauthorized")
		}

		return s.productRepo.Delete(ctx, tenantID, productID)
	})
}

func (s *ProductService) toResponse(product *models.Product) *ProductResponse {
	var images []string
	if product.Images != "" {
		json.Unmarshal([]byte(product.Images), &images)
	}

	return &ProductResponse{
		ID:          product.ID,
		SellerID:    product.SellerID,
		Title:       product.Title,
		Description: product.Description,
		ProductType: string(product.ProductType),
		Price:       product.Price,
		Currency:    product.Currency,
		Category:    product.Category,
		Images:      images,
		Stock:       product.Stock,
		IsActive:    product.IsActive,
		CreatedAt:   product.CreatedAt,
	}
}
