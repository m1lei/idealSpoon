package storage

import (
	"amazon/internal/domain"
)

func (s *Storage) GetProductsAll() ([]domain.ProductDb, error) {
	rows, err := s.db.Query(`SELECT * FROM products`)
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
