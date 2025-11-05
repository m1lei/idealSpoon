package domain

import (
	"context"
	"database/sql"
)

type CartLine struct {
	ProductID int64
	Quantity  int
	Artikul   string
	Name      string
	Stock     int
	UnitPrice int
}

type OrderLine struct {
	UserId     int64
	TotalPrice int64
	Status     string
}

type OrderItems struct {
	ProductID  int64
	OrderID    int64
	Name       string
	Artikul    string
	Quantity   int
	TotalPrice int64
	Stock      int
	UnitPrice  int
}

type OrderInsert struct {
	UserId     int64
	TotalPrice int64
}

type CheckoutInter interface {
	CheckCartById(ctx context.Context, userId int64) error
	GetCartItem(ctx context.Context, userId int64) ([]CartLine, error)

	//атомарная транзакция
	BeginTX() (*sql.Tx, error)
	DecrementStock(ctx context.Context, tx *sql.Tx, productID int64, stock int) error
	InsertOrder(ctx context.Context, tx *sql.Tx, order OrderInsert) (int64, error)
	InsertOrderItems(ctx context.Context, tx *sql.Tx, orderItems OrderItems) error
	OrderRemoveCart(ctx context.Context, tx *sql.Tx, userId int64) error
}
