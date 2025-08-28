package repositories

import (
	"context"

	"gorm.io/gorm"

	"retailer/internal/models"
)

type CustomerRepository interface {
	WithDB(db *gorm.DB) CustomerRepository
	Upsert(ctx context.Context, c *models.Customer) error
	GetByID(ctx context.Context, id string) (*models.Customer, error)
}

type customerRepository struct{ db *gorm.DB }

func NewCustomerRepository(db *gorm.DB) CustomerRepository { return &customerRepository{db: db} }

func (r *customerRepository) WithDB(db *gorm.DB) CustomerRepository {
	return &customerRepository{db: db}
}

func (r *customerRepository) Upsert(ctx context.Context, c *models.Customer) error {
	// Prefer FirstOrCreate for MySQL reliability
	return r.db.WithContext(ctx).Where("id = ?", c.ID).Attrs(models.Customer{Name: c.Name}).FirstOrCreate(c).Error
}

func (r *customerRepository) GetByID(ctx context.Context, id string) (*models.Customer, error) {
	var cust models.Customer
	if err := r.db.WithContext(ctx).First(&cust, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &cust, nil
}
