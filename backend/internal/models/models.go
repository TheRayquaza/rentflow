package models

import "time"

// --- Flow ---

type FlowStatus string

const (
	FlowStatusActive   FlowStatus = "active"
	FlowStatusArchived FlowStatus = "archived"
)

type Flow struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	Name        string       `json:"name" gorm:"not null"`
	Description string       `json:"description"`
	Status      FlowStatus   `json:"status" gorm:"default:'active'"`
	Constraints []Constraint `json:"constraints,omitempty" gorm:"foreignKey:FlowID;constraint:OnDelete:CASCADE"`
	Listings    []Listing    `json:"listings,omitempty" gorm:"foreignKey:FlowID;constraint:OnDelete:CASCADE"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// --- Constraint ---

type ConstraintType string

const (
	ConstraintTypeStructured ConstraintType = "structured"
	ConstraintTypeTextual    ConstraintType = "textual"
)

// Known structured constraint names (not exhaustive — backend accepts any string)
const (
	ConstraintPriceMax   = "price_max"
	ConstraintPriceMin   = "price_min"
	ConstraintSurfaceMin = "surface_min"
	ConstraintSurfaceMax = "surface_max"
	ConstraintRoomsMin   = "rooms_min"
	ConstraintRoomsMax   = "rooms_max"
	ConstraintFloorMin   = "floor_min"
	ConstraintFurnished  = "furnished"
	ConstraintCity       = "city"
	ConstraintDistrict   = "district"
)

type Constraint struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	FlowID    uint           `json:"flow_id" gorm:"not null"`
	Type      ConstraintType `json:"type" gorm:"not null"`
	Name      string         `json:"name" gorm:"not null"`
	Value     string         `json:"value" gorm:"not null"`
	Weight    float64        `json:"weight" gorm:"default:1.0"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// --- Listing ---

type ListingStatus string

const (
	ListingStatusNew       ListingStatus = "new"
	ListingStatusReviewed  ListingStatus = "reviewed"
	ListingStatusSelected  ListingStatus = "selected"
	ListingStatusRejected  ListingStatus = "rejected"
	ListingStatusContacted ListingStatus = "contacted"
)

type Listing struct {
	ID            uint          `json:"id" gorm:"primaryKey"`
	FlowID        uint          `json:"flow_id" gorm:"not null"`
	Source        string        `json:"source"`
	ExternalID    string        `json:"external_id"`
	Title         string        `json:"title"`
	Description   string        `json:"description"`
	Price         float64       `json:"price"`
	Charges       float64       `json:"charges"`
	Surface       float64       `json:"surface"`
	Rooms         int           `json:"rooms"`
	Bedrooms      int           `json:"bedrooms"`
	Floor         int           `json:"floor"`
	TotalFloors   int           `json:"total_floors"`
	Furnished     bool          `json:"furnished"`
	Address       string        `json:"address"`
	City          string        `json:"city"`
	District      string        `json:"district"`
	Latitude      float64       `json:"latitude"`
	Longitude     float64       `json:"longitude"`
	URL           string        `json:"url"`
	Images        string        `json:"images"` // JSON array of image URLs
	Contact       string        `json:"contact"`
	AvailableFrom *time.Time    `json:"available_from"`
	AIScore       float64       `json:"ai_score"`
	AIReview      string        `json:"ai_review"`
	AIPros        string        `json:"ai_pros"` // JSON array
	AICons        string        `json:"ai_cons"` // JSON array
	Status        ListingStatus `json:"status" gorm:"default:'new'"`
	Notes         string        `json:"notes"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}
