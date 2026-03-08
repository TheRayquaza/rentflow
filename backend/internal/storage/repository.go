package storage

import (
	"rentflow/backend/internal/models"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// ---- Flows ----

func (r *Repository) ListFlows() ([]models.Flow, error) {
	var flows []models.Flow
	err := r.db.Preload("Constraints").Find(&flows).Error
	return flows, err
}

func (r *Repository) GetFlow(id uint) (*models.Flow, error) {
	var flow models.Flow
	err := r.db.
		Preload("Constraints").
		Preload("Listings", func(db *gorm.DB) *gorm.DB {
			return db.Order("ai_score DESC, created_at DESC")
		}).
		First(&flow, id).Error
	return &flow, err
}

func (r *Repository) CreateFlow(flow *models.Flow) error {
	return r.db.Create(flow).Error
}

func (r *Repository) UpdateFlow(flow *models.Flow) error {
	return r.db.Save(flow).Error
}

func (r *Repository) DeleteFlow(id uint) error {
	return r.db.Delete(&models.Flow{}, id).Error
}

// ---- Constraints ----

func (r *Repository) ListConstraints(flowID uint) ([]models.Constraint, error) {
	var constraints []models.Constraint
	err := r.db.Where("flow_id = ?", flowID).Find(&constraints).Error
	return constraints, err
}

func (r *Repository) CreateConstraint(c *models.Constraint) error {
	return r.db.Create(c).Error
}

func (r *Repository) UpdateConstraint(c *models.Constraint) error {
	return r.db.Save(c).Error
}

func (r *Repository) DeleteConstraint(id uint) error {
	return r.db.Delete(&models.Constraint{}, id).Error
}

// ---- Listings ----

func (r *Repository) ListListings(flowID uint) ([]models.Listing, error) {
	var listings []models.Listing
	err := r.db.
		Where("flow_id = ?", flowID).
		Order("ai_score DESC, created_at DESC").
		Find(&listings).Error
	return listings, err
}

func (r *Repository) GetListing(id uint) (*models.Listing, error) {
	var listing models.Listing
	err := r.db.First(&listing, id).Error
	return &listing, err
}

func (r *Repository) CreateListing(l *models.Listing) error {
	return r.db.Create(l).Error
}

func (r *Repository) BulkCreateListings(listings []models.Listing) error {
	if len(listings) == 0 {
		return nil
	}
	return r.db.Create(&listings).Error
}

func (r *Repository) UpdateListing(l *models.Listing) error {
	return r.db.Save(l).Error
}

func (r *Repository) DeleteListing(id uint) error {
	return r.db.Delete(&models.Listing{}, id).Error
}

func (r *Repository) GetNewListings(flowID uint) ([]models.Listing, error) {
	var listings []models.Listing
	err := r.db.
		Where("flow_id = ? AND status = ?", flowID, models.ListingStatusNew).
		Find(&listings).Error
	return listings, err
}

func (r *Repository) GetListingsByStatus(flowID uint, status models.ListingStatus) ([]models.Listing, error) {
	var listings []models.Listing
	err := r.db.
		Where("flow_id = ? AND status = ?", flowID, status).
		Order("ai_score DESC").
		Find(&listings).Error
	return listings, err
}
