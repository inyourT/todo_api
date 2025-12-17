package service

import (
	"context"
	

	"github.com/inyourT/todo_api/internal/domain"
	"github.com/inyourT/todo_api/internal/dto"
	"github.com/inyourT/todo_api/internal/pkg/errors"
)

type customerService struct {
	customerRepository domain.CustomerRepository
}

func NewCustomer(customerRepository domain.CustomerRepository) domain.CustomerService {
	return &customerService{
		customerRepository: customerRepository,
	}
}

// Create implements domain.CustomerService.
func (c *customerService) Create(ctx context.Context, req dto.CreateCustomerRequest) error {
	customer := domain.Customer{
		Code: req.Code,
		Name: req.Name,
	}

	err := c.customerRepository.Create(ctx, &customer)
	if err != nil {
		if errors.IsDuplicateKey(err){
			return domain.ErrCustomerCodeAlReadyExist
		}
		return domain.ErrInternalServer
	}

	return nil
}

// Delete implements domain.CustomerService.
func (c *customerService) Delete(ctx context.Context, id string) error {
	return c.customerRepository.Delete(ctx, id)
}

// FindAll implements domain.CustomerService.
func (c *customerService) FindAll(ctx context.Context) ([]dto.CustomerData, error) {
	customers, err := c.customerRepository.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.CustomerData, 0, len(customers))
	for _, v := range customers{
		result = append(result, dto.CustomerData{
			ID: v.Id,
			Code: v.Code,
			Name: v.Name,
		})
	}
	return result, nil
}

// FindByID implements domain.CustomerService.
func (c *customerService) FindByID(ctx context.Context, id string) (dto.CustomerData, error) {
	customer, err := c.customerRepository.FindByID(ctx, id)
	if err != nil {
		return dto.CustomerData{}, err
	}

	return dto.CustomerData{
		ID: customer.Id,
		Code: customer.Code,
		Name: customer.Name,
	}, nil
}

// Update implements domain.CustomerService.
func (c *customerService) Update(ctx context.Context, req dto.UpdateCustomerRequest) error {
	customer, err := c.customerRepository.FindByID(ctx, req.ID)
	if err != nil {
		return err
	}

	customer.Code = req.Code
	customer.Name = req.Name

	return c.customerRepository.Update(ctx, customer)
}
