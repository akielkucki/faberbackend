package types

import (
	"net/http"
	"time"

	"gorm.io/gorm"
)

type Car struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	Brand     string `gorm:"not null;index" json:"brand"`
	Name      string `gorm:"not null" json:"name"`
	Price     int    `gorm:"not null;index" json:"price"`
	Note      string `gorm:"type:text" json:"note"`
	IsLanding bool   `gorm:"default:false;index" json:"isLanding"`

	// Media fields (denormalized for performance)
	LandingImage string `json:"landingImage"`

	// Specs fields (denormalized)
	CarType   string `gorm:"index" json:"carType"`
	FuelType  string `gorm:"index" json:"fuelType"`
	Condition int    `gorm:"index" json:"condition"`
	Color     string `gorm:"index" json:"color"`
	Cylinder  int    `json:"cylinder"`
	CC        int    `json:"cc"`
	Year      int    `gorm:"not null;index" json:"year"`
	KM        int    `gorm:"index" json:"km"`

	// Relationships
	Images []CarImage `gorm:"foreignKey:CarID;constraint:OnDelete:CASCADE" json:"images"`

	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
type Middleware func(http.Handler) http.Handler
type CarImage struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	CarID uint   `gorm:"not null;index" json:"carId"`
	URL   string `gorm:"not null" json:"url"`
	Order int    `gorm:"default:0" json:"order"` // For maintaining image order
}

// TableName overrides the table name
func (Car) TableName() string {
	return "cars"
}

func (CarImage) TableName() string {
	return "car_images"
}
