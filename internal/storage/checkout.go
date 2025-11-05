package storage

import (
	"amazon/internal/domain"
	"context"
	"database/sql"
	"fmt"
)

// найти коризину пользователя по id, если она сущетствует значит не пуста
func (s *Storage) CheckCartById(ctx context.Context, userId int64) error {
	stmt, err := s.db.PrepareContext(ctx, `SELECT COUNT(*) FROM cart_items WHERE user_id = ?`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	var count int64
	err = stmt.QueryRowContext(ctx, userId).Scan(&count)
	if count > 0 {
		return nil
	}
	return err
}

func (s *Storage) GetCartItem(ctx context.Context, userId int64) ([]domain.CartLine, error) {
	stmt, err := s.db.PrepareContext(ctx, `SELECT
  ci.product_id,
  ci.quantity,
  p.artikul,
  p.name,
  p.price,
  p.stock
FROM cart_items AS ci
JOIN products   AS p ON p.id = ci.product_id
WHERE ci.user_id = ?
  AND p.is_active = 1
ORDER BY ci.added_at ASC;
`)
	if err != nil {
		return []domain.CartLine{}, err
	}
	rows, err := stmt.QueryContext(ctx, userId)
	if err != nil {
		return []domain.CartLine{}, err
	}
	defer rows.Close()
	var cartLine []domain.CartLine
	for rows.Next() {
		var cartItem domain.CartLine
		err = rows.Scan(&cartItem.ProductID, &cartItem.Quantity, &cartItem.Artikul, &cartItem.Name, &cartItem.UnitPrice, &cartItem.Stock)
		if err != nil {
			return cartLine, err
		}
		cartLine = append(cartLine, cartItem)
	}
	fmt.Println(cartLine)
	return cartLine, nil
}

// АТОМАРНАЯ ТРАНЗАКЦИЯ
func (s *Storage) BeginTX() (*sql.Tx, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	return tx, nil
}

func (s *Storage) DecrementStock(ctx context.Context, tx *sql.Tx, productID int64, stock int) error {
	_, err := tx.ExecContext(ctx, `UPDATE products SET stock = stock - ? WHERE id = ? AND stock >= ?`, stock, productID, stock)
	if err != nil {
		return err
	}
	return nil
}

func (s *Storage) InsertOrder(ctx context.Context, tx *sql.Tx, order domain.OrderInsert) (int64, error) {
	rows, err := tx.ExecContext(ctx, `INSERT INTO orders(user_id, total_price) VALUES (?,?)`, order.UserId, order.TotalPrice)
	if err != nil {
		return 0, err
	}
	id, err := rows.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Storage) InsertOrderItems(ctx context.Context, tx *sql.Tx, orderItems domain.OrderItems) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO order_items(order_id, product_id, artikul, name, quantity, line_price, unit_price) VALUES (?,?,?,?,?,?,?)`,
		orderItems.OrderID, orderItems.ProductID, orderItems.Artikul, orderItems.Name, orderItems.Quantity, orderItems.TotalPrice, orderItems.UnitPrice)
	if err != nil {
		return err
	}
	return nil
}
func (s *Storage) OrderRemoveCart(ctx context.Context, tx *sql.Tx, userId int64) error {
	stmt, err := tx.PrepareContext(ctx, `DELETE FROM cart_items WHERE user_id = ?`)
	if err != nil {
		return err
	}
	_, err = stmt.Exec(userId)
	if err != nil {
		return err
	}
	return nil
}
