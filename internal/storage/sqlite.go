package storage

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3" //init sql driver
)

type Storage struct {
	db *sql.DB
}

const (
	schemy = `CREATE TABLE IF NOT EXISTS users (
id INTEGER PRIMARY KEY AUTOINCREMENT,
email TEXT NOT NULL UNIQUE,
password_hash TEXT NOT NULL,
role TEXT NOT NULL DEFAULT 'user',
created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
)

func New(storagePath string) (*Storage, error) {
	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, err
	}
	stmt, err := db.Prepare(schemy)
	if err != nil {
		return nil, err
	}
	_, err = stmt.Exec()
	if err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

func (s *Storage) SaveUser(email string, password string) (int64, error) {
	stmt, err := s.db.Prepare("INSERT INTO users(email, password_hash) VALUES(?, ?)")
	if err != nil {
		return 0, err
	}

	res, err := stmt.Exec(email, password)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *Storage) FindUser(email string) (int64, string, error) {
	stmt, err := s.db.Prepare("SELECT id, password_hash FROM users WHERE email = ?")
	if err != nil {
		return 0, "", err
	}

	var userID int64
	var hash string
	err = stmt.QueryRow(email).Scan(&userID, &hash)
	if err != nil {
		return 0, "", err
	}

	return userID, hash, nil
}
