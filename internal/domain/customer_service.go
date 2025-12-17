package domain

import (
	"context"

	"github.com/inyourT/todo_api/internal/dto"
)

type CustomerService interface {
	FindAll(ctx context.Context) ([]dto.CustomerData, error)
	FindByID(ctx context.Context, id string) (dto.CustomerData, error)
	Create(ctx context.Context, req dto.CreateCustomerRequest) error
	Update(ctx context.Context, req dto.UpdateCustomerRequest) error
	Delete(ctx context.Context, id string) error
}
