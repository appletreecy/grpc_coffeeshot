package domain

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

type OrderItem struct {
	SKU string
	Qty uint32
}

type Order struct {
	ID          string
	Customer    string
	Items       []OrderItem
	Status      string
	CreatedUnix int64
}

func NewOrder(customer string, items []OrderItem) Order {
	return Order{
		ID:          randID(),
		Customer:    customer,
		Items:       items,
		Status:      "Pending",
		CreatedUnix: time.Now().Unix(),
	}
}

func randID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
