package services

import (
	"context"

	"retailer/internal/models"
	"retailer/internal/repositories"
)

type CustomerService interface {
	Upsert(ctx context.Context, c *models.Customer) error
	GetByID(ctx context.Context, id string) (*models.Customer, error)
}

type customerService struct {
	repo repositories.CustomerRepository
}

func NewCustomerService(repo repositories.CustomerRepository) CustomerService {
	return &customerService{repo: repo}
}

func (s *customerService) Upsert(ctx context.Context, c *models.Customer) error {
	return s.repo.Upsert(ctx, c)
}
func (s *customerService) GetByID(ctx context.Context, id string) (*models.Customer, error) {
	return s.repo.GetByID(ctx, id)
}
