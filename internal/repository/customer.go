package repository

import (
	"context"

	"github.com/inyourT/todo_api/internal/domain"
	"gorm.io/gorm"
)

type customerRepository struct {
	db *gorm.DB
}

func NewCustomer(db *gorm.DB) domain.CustomerRepository {
	return &customerRepository{
		db: db,
	}
}

// Create implements domain.CustomerRepository.
func (cr *customerRepository) Create(ctx context.Context, c *domain.Customer) error {
	return cr.db.WithContext(ctx).Create(c).Error
}

// Delete implements domain.CustomerRepository.
func (cr *customerRepository) Delete(ctx context.Context, id string) error {
	return cr.db.WithContext(ctx).Delete(&domain.Customer{}, "id = ?", id).Error
}

// FindAll implements domain.CustomerRepository.
func (cr *customerRepository) FindAll(ctx context.Context) ([]domain.Customer, error) {
	var customers []domain.Customer
	err := cr.db.WithContext(ctx).Find(&customers).Error
	return customers, err
}

// FindByID implements domain.CustomerRepository.
func (cr *customerRepository) FindByID(ctx context.Context, id string) (*domain.Customer, error) {
	var customer domain.Customer
	err := cr.db.WithContext(ctx).First(&customer, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

// Update implements domain.CustomerRepository.
func (cr *customerRepository) Update(ctx context.Context, c *domain.Customer) error {
	return cr.db.WithContext(ctx).Save(c).Error
}
