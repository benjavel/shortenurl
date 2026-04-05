package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type PostgresStore struct {
	db *sql.DB
}

func (s *PostgresStore) InitSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS urls (
		short_hash VARCHAR(15) PRIMARY KEY,
		original_url VARCHAR(250) NOT NULL,
		created_time TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := s.db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}

	fmt.Println("Database schema is ready")
	return nil
}

func NewPostgresStore(connStr string) (*PostgresStore, error) {

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	for i := 0; i < 5; i++ {
		err = db.Ping()
		if err == nil {
			break
		}
		fmt.Println("Waiting for database to be ready...")
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("could not connect to postgres after retries: %v", err)
	}

	// pool limits
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Save(originalURL string, shortHash string) error {
	query := `INSERT INTO urls (short_hash, original_url) 
			  VALUES ($1, $2)`

	_, err := s.db.Exec(query, shortHash, originalURL)
	return err
}

func (s *PostgresStore) Get(shortHash string) (string, error) {
	var originalURL string
	query := `SELECT original_url FROM urls WHERE short_hash = $1`

	err := s.db.QueryRow(query, shortHash).Scan(&originalURL)
	if err != nil {
		return "", err
	}
	return originalURL, nil
}

func (s *PostgresStore) Close() error {
	fmt.Println("Closing database connection pool...")
	return s.db.Close()
}

func (s *PostgresStore) Exists(hash string) (bool, error) {
	var exists bool
	err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM urls WHERE short_hash = $1)`, hash).Scan(&exists)
	return exists, err
}
