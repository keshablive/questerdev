package repositories

import (
	"context"
	"math"
	"quester/internal/shared/database"

	"quester/internal/modules/marketplace/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ListingRepository handles listing data access
type ListingRepository struct {
	db *gorm.DB
}

// NewListingRepository creates a new listing repository
func NewListingRepository(db *gorm.DB) *ListingRepository {
	return &ListingRepository{db: db}
}

// Create creates a new listing
func (r *ListingRepository) Create(ctx context.Context, listing *models.Listing) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).Create(listing).Error
}

// FindByID finds a listing by ID
func (r *ListingRepository) FindByID(ctx context.Context, tenantID, listingID uuid.UUID) (*models.Listing, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var listing models.Listing
	err := db.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND is_active = true", tenantID, listingID).
		First(&listing).Error
	return &listing, err
}

// Update updates a listing
func (r *ListingRepository) Update(ctx context.Context, tenantID uuid.UUID, listing *models.Listing) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, listing.ID).
		Save(listing).Error
}

// Delete soft deletes a listing
func (r *ListingRepository) Delete(ctx context.Context, tenantID, listingID uuid.UUID) error {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	return db.WithContext(ctx).
		Where("tenant_id = ? AND id = ?", tenantID, listingID).
		Delete(&models.Listing{}).Error
}

// List returns active listings
func (r *ListingRepository) List(ctx context.Context, tenantID uuid.UUID, listingType, category string, page, pageSize int) ([]models.Listing, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var listings []models.Listing
	var total int64

	offset := (page - 1) * pageSize
	query := db.WithContext(ctx).Model(&models.Listing{}).
		Where("tenant_id = ? AND is_active = true", tenantID)

	if listingType != "" {
		query = query.Where("type = ?", listingType)
	}
	if category != "" {
		query = query.Where("category = ?", category)
	}

	query.Count(&total)

	err := query.Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&listings).Error

	return listings, total, err
}

// ListByUser returns listings by user
func (r *ListingRepository) ListByUser(ctx context.Context, tenantID, userID uuid.UUID, page, pageSize int) ([]models.Listing, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var listings []models.Listing
	var total int64

	offset := (page - 1) * pageSize

	db.WithContext(ctx).Model(&models.Listing{}).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Count(&total)

	err := db.WithContext(ctx).
		Where("tenant_id = ? AND user_id = ?", tenantID, userID).
		Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&listings).Error

	return listings, total, err
}

// SearchNearby searches listings within radius (km)
func (r *ListingRepository) SearchNearby(ctx context.Context, tenantID uuid.UUID, lat, lng, radiusKm float64, listingType string, page, pageSize int) ([]models.Listing, int64, error) {
	db := r.db
	if tx, ok := database.GetTxFromContext(ctx); ok {
		db = tx
	}
	var listings []models.Listing
	var total int64

	offset := (page - 1) * pageSize

	// Haversine formula approximation
	// 1 degree latitude = ~111 km
	latDelta := radiusKm / 111.0
	lngDelta := radiusKm / (111.0 * math.Cos(lat*math.Pi/180))

	query := db.WithContext(ctx).Model(&models.Listing{}).
		Where("tenant_id = ? AND is_active = true", tenantID).
		Where("latitude BETWEEN ? AND ?", lat-latDelta, lat+latDelta).
		Where("longitude BETWEEN ? AND ?", lng-lngDelta, lng+lngDelta)

	if listingType != "" {
		query = query.Where("type = ?", listingType)
	}

	query.Count(&total)

	err := query.Order("created_at DESC").
		Offset(offset).Limit(pageSize).
		Find(&listings).Error

	return listings, total, err
}
