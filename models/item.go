package models

import "time"

type Item struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Sku       string     `json:"sku"`
	Price     int64      `json:"price"`
	Stock     int64      `json:"stock"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}
