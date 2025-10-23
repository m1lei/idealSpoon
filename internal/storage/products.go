package storage

import (
	"amazon/internal/domain"
	"context"
	"strings"
)

func (s *Storage) GetProductsAll(ctx context.Context, f domain.ProductQuery) ([]domain.ProductDb, error) {
	query := `SELECT id, artikul, name, description, price, stock, is_active, created_at FROM products`
	var args []any
	var cond []string

	if f.Name != "" {
		cond = append(cond, "name LIKE ?")
		args = append(args, "%"+f.Name+"%")
	}
	if f.MinPrice > 0 {
		cond = append(cond, "price >= ?")
		args = append(args, f.MinPrice)
	}
	if f.MaxPrice > 0 {
		cond = append(cond, "price <= ?")
		args = append(args, f.MaxPrice)
	}
	if len(cond) > 0 {
		query += " WHERE " + strings.Join(cond, " AND ")
	}
	query += " ORDER BY created_at DESC"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var products []domain.ProductDb
	for rows.Next() {
		var p domain.ProductDb
		err := rows.Scan(&p.Id, &p.Articul, &p.Name, &p.Description, &p.Price, &p.Stock, &p.IsActive, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (s *Storage) SaveProduct(p domain.ProductSave) error {
	stmt, err := s.db.Prepare(`INSERT INTO products(artikul, name, description, price, stock) VALUES(?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	_, err = stmt.Exec(p.Articul, p.Name, p.Description, p.Price, p.Stock)
	if err != nil {
		return err
	}
	return nil
}
func (s *Storage) GetProductByID(ctx context.Context, id int64) (domain.ProductDb, error) {
	stmt, err := s.db.PrepareContext(ctx, `SELECT id, artikul, name, description, price, stock, is_active, created_at FROM products WHERE id=?`)
	if err != nil {
		return domain.ProductDb{}, err
	}
	rows := stmt.QueryRowContext(ctx, id)
	var p domain.ProductDb
	err = rows.Scan(&p.Id, &p.Articul, &p.Name, &p.Description, &p.Price, &p.Stock, &p.IsActive, &p.CreatedAt)
	if err != nil {
		return domain.ProductDb{}, err
	}

	return p, nil
}
