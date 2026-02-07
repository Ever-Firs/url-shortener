package storage

import "database/sql"

type SQLiteStorage struct {
	db *sql.DB
}

func NewSQLiteStorage(db *sql.DB) *SQLiteStorage {
	return &SQLiteStorage{db: db}
}

func (s *SQLiteStorage) SaveURL(id, original_url string) error {
	_, err := s.db.Exec(`
	INSERT INTO urls (id, original_url) VALUES (?, ?)
	`, id, original_url)
	return err
}

func (s *SQLiteStorage) GetURL(id string) (string, error) {
	var url string

	err := s.db.QueryRow(`
	SELECT original_url FROM urls WHERE id = ?
	`, id).Scan(&url)
	return url, err
}

func (s *SQLiteStorage) InitDB() error {
	_, err := s.db.Exec(`
	CREATE TABLE IF NOT EXISTS urls (
		id TEXT PRIMARY KEY,
		original_url TEXT NOT NULL
	)`)
	return err
}
