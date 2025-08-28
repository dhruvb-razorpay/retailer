package repositories

import (
	"context"
	"time"

	"gorm.io/gorm"

	"retailer/internal/models"
)

type OrderRepository interface {
	WithDB(db *gorm.DB) OrderRepository
	Create(ctx context.Context, o *models.Order) error
	GetByID(ctx context.Context, id string) (*models.Order, error)
	ListByCustomer(ctx context.Context, customerID string) ([]models.Order, error)
	ListAll(ctx context.Context) ([]models.Order, error)
	GetLastOrderTime(ctx context.Context, customerID string) (*time.Time, error)
}

type orderRepository struct{ db *gorm.DB }

func NewOrderRepository(db *gorm.DB) OrderRepository { return &orderRepository{db: db} }

func (r *orderRepository) WithDB(db *gorm.DB) OrderRepository { return &orderRepository{db: db} }

func (r *orderRepository) Create(ctx context.Context, o *models.Order) error {
	return r.db.WithContext(ctx).Create(o).Error
}

func (r *orderRepository) GetByID(ctx context.Context, id string) (*models.Order, error) {
	var ord models.Order
	if err := r.db.WithContext(ctx).First(&ord, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &ord, nil
}

func (r *orderRepository) ListByCustomer(ctx context.Context, customerID string) ([]models.Order, error) {
	var orders []models.Order
	if err := r.db.WithContext(ctx).Where("customer_id = ?", customerID).Order("created_at desc").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *orderRepository) ListAll(ctx context.Context) ([]models.Order, error) {
	var orders []models.Order
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *orderRepository) GetLastOrderTime(ctx context.Context, customerID string) (*time.Time, error) {
	var ord models.Order
	if err := r.db.WithContext(ctx).Where("customer_id = ?", customerID).Order("created_at desc").Limit(1).Find(&ord).Error; err != nil {
		return nil, err
	}
	if ord.ID == "" {
		return nil, nil
	}
	return &ord.CreatedAt, nil
}
