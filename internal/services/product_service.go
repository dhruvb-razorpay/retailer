package services

import (
	"context"
	"errors"

	"retailer/internal/models"
	"retailer/internal/repositories"
	"retailer/internal/utils"
)

type ProductService interface {
	Create(ctx context.Context, name string, price, quantity int64) (*models.Product, error)
	Update(ctx context.Context, id string, price, quantity *int64) (*models.Product, error)
	GetByID(ctx context.Context, id string) (*models.Product, error)
	List(ctx context.Context) ([]models.Product, error)
}

type productService struct {
	repo repositories.ProductRepository
}

func NewProductService(repo repositories.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) Create(ctx context.Context, name string, price, quantity int64) (*models.Product, error) {
	if name == "" || price < 0 || quantity < 0 {
		return nil, errors.New("invalid product data")
	}
	p := &models.Product{
		ID:       utils.GenerateID("PROD", 8),
		Name:     name,
		Price:    price,
		Quantity: quantity,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *productService) Update(ctx context.Context, id string, price, quantity *int64) (*models.Product, error) {
	// For safety, avoid negative price/quantity
	if price != nil && *price < 0 {
		return nil, errors.New("invalid price")
	}
	if quantity != nil && *quantity < 0 {
		return nil, errors.New("invalid quantity")
	}
	updates := make(map[string]interface{})
	if price != nil {
		updates["price"] = *price
	}
	if quantity != nil {
		updates["quantity"] = *quantity
	}
	if len(updates) == 0 {
		return nil, errors.New("no fields to update")
	}
	return s.repo.Update(ctx, id, updates)
}

func (s *productService) GetByID(ctx context.Context, id string) (*models.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *productService) List(ctx context.Context) ([]models.Product, error) {
	return s.repo.List(ctx)
}
