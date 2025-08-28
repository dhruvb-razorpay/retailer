package models

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID        string    `gorm:"primaryKey;size:16" json:"id"`
	Name      string    `gorm:"uniqueIndex;size:120;not null" json:"product_name"`
	Price     int64     `gorm:"not null" json:"price"`
	Quantity  int64     `gorm:"not null" json:"quantity"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"-"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"-"`
}

type Customer struct {
	ID          string         `gorm:"primaryKey;size:16" json:"id"`
	Name        string         `gorm:"size:120;not null" json:"name"`
	Email       string         `gorm:"size:200;uniqueIndex" json:"email"`
	LastOrderAt *time.Time     `json:"-"`
	Orders      []Order        `json:"-"`
	CreatedAt   time.Time      `gorm:"autoCreateTime" json:"-"`
	UpdatedAt   time.Time      `gorm:"autoUpdateTime" json:"-"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

type OrderStatus string

const (
	OrderPlaced    OrderStatus = "order placed"
	OrderProcessed OrderStatus = "processed"
	OrderFailed    OrderStatus = "failed"
)

type Order struct {
	ID         string      `gorm:"primaryKey;size:16" json:"id"`
	CustomerID string      `gorm:"index;size:16;not null" json:"customer_id"`
	ProductID  string      `gorm:"index;size:16;not null" json:"product_id"`
	Quantity   int64       `gorm:"not null" json:"quantity"`
	Status     OrderStatus `gorm:"size:20;not null" json:"status"`
	CreatedAt  time.Time   `gorm:"autoCreateTime" json:"created_at"`
}
