package models

import "time"

type Product struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	Picture     string    `gorm:"type:text;not null;default:''" json:"picture"`
	Description string    `gorm:"type:text;not null;default:''" json:"description"`
	Price       int64     `gorm:"not null;index;check:chk_products_price,price > 0" json:"price"`
	Stock       int       `gorm:"not null;default:0;check:chk_products_stock,stock >= 0" json:"stock"`
	CreatedAt   time.Time `gorm:"index;autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Product) TableName() string {
	return "products"
}
