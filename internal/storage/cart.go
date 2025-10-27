package storage

import (
	"amazon/internal/domain"
	"context"
)

// Добавить товар
func (s *Storage) AddToCart(ctx context.Context, userId int64, productId int64, quantity int64) error {
	stmt, err := s.db.PrepareContext(ctx, `INSERT INTO cart_items(user_id, product_id, quantity) VALUES(?, ?, ?)`)
	if err != nil {
		return err
	}
	_, err = stmt.Exec(userId, productId, quantity)
	if err != nil {
		return err
	}
	return nil
}

// удалить корзину полностью
func (s *Storage) RemoveCart(ctx context.Context, userId int64) error {
	stmt, err := s.db.PrepareContext(ctx, `DELETE FROM cart_items WHERE user_id = ?`)
	if err != nil {
		return err
	}
	_, err = stmt.Exec(userId)
	if err != nil {
		return err
	}
	return nil
}

// Удалить товар по его id
func (s *Storage) RemoveByProductId(ctx context.Context, productId int64) error {
	stmt, err := s.db.PrepareContext(ctx, `DELETE FROM cart_items WHERE product_id = ?`)
	if err != nil {
		return err
	}
	_, err = stmt.Exec(productId)
	if err != nil {
		return err
	}
	return nil

}

// Получить полностью корзину
func (s *Storage) GetCart(ctx context.Context, userId int64) ([]domain.CartItem, error) {
	stmt, err := s.db.PrepareContext(ctx, `SELECT id, user_id, product_id, quantity, added_at FROM cart_items WHERE user_id = ?`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.QueryContext(ctx, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cartItems []domain.CartItem
	for rows.Next() {
		var cartItem domain.CartItem
		err = rows.Scan(
			&cartItem.Id,
			&cartItem.UserId,
			&cartItem.ProductId,
			&cartItem.Quantity,
			&cartItem.AddedAt)
		if err != nil {
			return nil, err
		}
		cartItems = append(cartItems, cartItem)
	}
	return cartItems, nil
}

func (s *Storage) SetQuantity(ctx context.Context, userId int64, productId int64, quantity int64) error {
	stmt, err := s.db.PrepareContext(ctx, `UPDATE cart_items SET quantity = ? WHERE user_id = ? AND product_id = ?`)
	if err != nil {
		return err
	}
	_, err = stmt.ExecContext(ctx, quantity, userId, productId)
	if err != nil {
		return err
	}
	return nil
}
