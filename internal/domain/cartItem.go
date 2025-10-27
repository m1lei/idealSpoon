package domain

import (
	"context"
	"time"
)

type CartItem struct {
	Id        int64
	UserId    int64
	ProductId int64
	Quantity  int64
	AddedAt   time.Time
}

type CartInter interface {
	AddToCart(ctx context.Context, userId int64, productId int64, quantity int64) error
	RemoveCart(ctx context.Context, userId int64) error
	RemoveByProductId(ctx context.Context, productId int64) error
	GetCart(ctx context.Context, userId int64) ([]CartItem, error)
	SetQuantity(ctx context.Context, userId int64, productId int64, quantity int64) error
}
