package repositories

import (
	"context"

	"gorm.io/gorm"

	"retailer/internal/models"
)

type ProductRepository interface {
	WithDB(db *gorm.DB) ProductRepository
	Create(ctx context.Context, p *models.Product) error
	Update(ctx context.Context, id string, updates map[string]interface{}) (*models.Product, error)
	GetByID(ctx context.Context, id string) (*models.Product, error)
	List(ctx context.Context) ([]models.Product, error)
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository { return &productRepository{db: db} }

func (r *productRepository) WithDB(db *gorm.DB) ProductRepository { return &productRepository{db: db} }

func (r *productRepository) Create(ctx context.Context, p *models.Product) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *productRepository) Update(ctx context.Context, id string, updates map[string]interface{}) (*models.Product, error) {
	var prod models.Product
	if err := r.db.WithContext(ctx).First(&prod, "id = ?", id).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&prod).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &prod, nil
}

func (r *productRepository) GetByID(ctx context.Context, id string) (*models.Product, error) {
	var prod models.Product
	if err := r.db.WithContext(ctx).First(&prod, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &prod, nil
}

func (r *productRepository) List(ctx context.Context) ([]models.Product, error) {
	var prods []models.Product
	if err := r.db.WithContext(ctx).Order("name asc").Find(&prods).Error; err != nil {
		return nil, err
	}
	return prods, nil
}
