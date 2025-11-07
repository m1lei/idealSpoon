package service

import (
	"amazon/internal/domain"
	"context"
	"log/slog"
)

func Checkout(log *slog.Logger, ctx context.Context, userId int64, inter domain.CheckoutInter) (domain.OrderLine, error) {
	err := inter.CheckCartById(ctx, userId)
	if err != nil {
		log.Error("service/checkout:13", err.Error())
		return domain.OrderLine{}, err
	}

	var cart []domain.CartLine
	cart, err = inter.GetCartItem(ctx, userId)
	log.Debug(",", cart)
	if err != nil {
		log.Error("service/checkout:20", err.Error())
		return domain.OrderLine{}, err
	}
	var totalOrder int64 //сумма всего заказа
	var items []domain.OrderItems
	for _, c := range cart {
		linePrice := int64(c.Quantity * c.UnitPrice)
		log.Debug(",", linePrice)
		items = append(items, domain.OrderItems{
			ProductID:  c.ProductID,
			Quantity:   c.Quantity,
			Artikul:    c.Artikul,
			Name:       c.Name,
			Stock:      c.Stock,
			UnitPrice:  c.UnitPrice,
			TotalPrice: linePrice,
		})
		log.Debug("3213", items)
		totalOrder += linePrice
	}

	tx, err := inter.BeginTX()
	if err != nil {
		log.Error("service/checkout:42", err.Error())
		return domain.OrderLine{}, err
	}
	commited := false
	defer func() {
		if !commited {
			_ = tx.Rollback()
		}
	}()
	for _, c := range cart {
		err = inter.DecrementStock(ctx, tx, c.ProductID, c.Quantity)
		if err != nil {
			log.Error("service/checkout:54", err.Error())
			return domain.OrderLine{}, err
		}
	}

	var order domain.OrderInsert
	order = domain.OrderInsert{
		UserId:     userId,
		TotalPrice: totalOrder,
	}
	orderId, err := inter.InsertOrder(ctx, tx, order)
	if err != nil {
		log.Error("service/checkout:65", err.Error())
		return domain.OrderLine{}, err
	}
	for i := range items {
		items[i].OrderID = orderId
		log.Debug("service", items[i])
		err = inter.InsertOrderItems(ctx, tx, items[i])
		if err != nil {
			log.Error("service/checkout:72", err.Error())
			return domain.OrderLine{}, err
		}
	}
	err = inter.OrderRemoveCart(ctx, tx, userId)
	if err != nil {
		log.Error("service/checkout:78", err.Error())
		return domain.OrderLine{}, err
	}
	err = tx.Commit()
	if err != nil {
		log.Error("service/checkout:83", err.Error())
		return domain.OrderLine{}, err
	}
	commited = true
	return domain.OrderLine{
		UserId:     userId,
		TotalPrice: totalOrder,
		Status:     "pending",
	}, nil
}
