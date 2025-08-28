package services

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"retailer/internal/models"
	"retailer/internal/repositories"
	"retailer/internal/utils"
)

const customerCooldown = 5 * time.Minute

type OrderService interface {
	PlaceOrder(ctx context.Context, db *gorm.DB, customerID, productID string, quantity int64) (*models.Order, error)
	GetByID(ctx context.Context, id string) (*models.Order, error)
	ListByCustomer(ctx context.Context, customerID string) ([]models.Order, error)
	ListAll(ctx context.Context) ([]models.Order, error)
}

type orderService struct {
	products      repositories.ProductRepository
	orders        repositories.OrderRepository
	customers     repositories.CustomerRepository
	customerLocks *utils.KeyedMutex
	productLocks  *utils.KeyedMutex
}

func NewOrderService(p repositories.ProductRepository, o repositories.OrderRepository, c repositories.CustomerRepository) OrderService {
	return &orderService{products: p, orders: o, customers: c, customerLocks: utils.NewKeyedMutex(), productLocks: utils.NewKeyedMutex()}
}

func (s *orderService) PlaceOrder(ctx context.Context, db *gorm.DB, customerID, productID string, quantity int64) (*models.Order, error) {
	if customerID == "" || productID == "" || quantity <= 0 {
		return nil, errors.New("invalid order data")
	}

	// Lock customer to enforce cooldown
	s.customerLocks.Lock(customerID)
	defer s.customerLocks.Unlock(customerID)

	lastTime, err := s.orders.GetLastOrderTime(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if lastTime != nil && time.Since(*lastTime) < customerCooldown {
		return nil, errors.New("cooldown period active; please retry later")
	}

	// Lock product to protect stock updates
	s.productLocks.Lock(productID)
	defer s.productLocks.Unlock(productID)

	var createdOrder *models.Order
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Use transaction-scoped repositories
		prodRepoTx := s.products.WithDB(tx)
		orderRepoTx := s.orders.WithDB(tx)

		// Re-read product inside transaction
		prod, err := prodRepoTx.GetByID(ctx, productID)
		if err != nil {
			return err
		}
		if prod.Quantity < quantity {
			return errors.New("insufficient stock")
		}

		// Deduct stock
		newQty := prod.Quantity - quantity
		if _, err := prodRepoTx.Update(ctx, productID, map[string]interface{}{"quantity": newQty}); err != nil {
			return err
		}

		// Ensure customer row exists using a robust UPSERT
		if err := tx.Exec("INSERT INTO customers (id, name, created_at, updated_at) VALUES (?, ?, NOW(), NOW()) ON DUPLICATE KEY UPDATE name=VALUES(name)", customerID, customerID).Error; err != nil {
			return err
		}

		// Create order
		ord := &models.Order{
			ID:         utils.GenerateID("ORD", 8),
			CustomerID: customerID,
			ProductID:  productID,
			Quantity:   quantity,
			Status:     models.OrderPlaced,
			CreatedAt:  time.Now(),
		}
		if err := orderRepoTx.Create(ctx, ord); err != nil {
			return err
		}
		createdOrder = ord
		return nil
	})
	if err != nil {
		return nil, err
	}
	return createdOrder, nil
}

func (s *orderService) GetByID(ctx context.Context, id string) (*models.Order, error) {
	return s.orders.GetByID(ctx, id)
}

func (s *orderService) ListByCustomer(ctx context.Context, customerID string) ([]models.Order, error) {
	return s.orders.ListByCustomer(ctx, customerID)
}

func (s *orderService) ListAll(ctx context.Context) ([]models.Order, error) {
	return s.orders.ListAll(ctx)
}
