package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Customer struct {
	Id        string `gorm:"primaryKey;type:uuid"`
	Code      string `gorm:"unique;not null"`
	Name      string `gorm:"not null"`
	CreatedAt *time.Time
	UpdatedAt *time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (c *Customer) BeforeCreate(tx *gorm.DB) error {
	c.Id = uuid.NewString()
	return nil
}