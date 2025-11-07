package storage

import (
	"database/sql"
	"os"
	"time"

	_ "github.com/mattn/go-sqlite3" //init sql driver
)

type Storage struct {
	db *sql.DB
}

// DB возвращает внутреннее соединение к базе.
// Используется только в тестах (например, для прямого SQL).
func (s *Storage) DB() *sql.DB {
	return s.db
}

func New(storagePath string) (*Storage, error) {
	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile("internal/storage/migration/002_product.sql")
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(string(content))
	if err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

// models users
func (s *Storage) SaveUser(email string, password string) (int64, error) {
	stmt, err := s.db.Prepare("INSERT INTO users(email, password_hash, role) VALUES(?, ?, ?)")
	if err != nil {
		return 0, err
	}

	res, err := stmt.Exec(email, password, "admin")
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Storage) FindUser(email string) (int64, string, string, error) {
	stmt, err := s.db.Prepare("SELECT id, password_hash, role FROM users WHERE email = ?")
	if err != nil {
		return 0, "", "", err
	}

	var userID int64
	var hash string
	var role string
	err = stmt.QueryRow(email).Scan(&userID, &hash, &role)
	if err != nil {
		return 0, "", "", err
	}

	return userID, hash, role, nil
}

func (s *Storage) FindUserById(id int64) (string, string, error) {
	stmt, err := s.db.Prepare("SELECT email, created_at FROM users WHERE id = ?")
	if err != nil {
		return "", "", err
	}
	var email string
	var createdAt time.Time
	err = stmt.QueryRow(id).Scan(&email, &createdAt)
	if err != nil {
		return "", "", err
	}
	return email, createdAt.Format(time.RFC3339), nil
}
