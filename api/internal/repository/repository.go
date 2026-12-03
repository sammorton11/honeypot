package repository

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sammorton11/honeypot-proxy/internal/database"
	"github.com/sammorton11/honeypot-proxy/internal/models"
)

type AttemptStoreInterface interface {
	Health(ctx context.Context) error
	GetByID(ctx context.Context, id int) (models.Attempt, error)
	GetAll(ctx context.Context) ([]models.Attempt, error)
	Update(ctx context.Context, id int) error
	DeleteByID(ctx context.Context, id int) error
	DeleteAll(ctx context.Context) error
	Insert(ctx context.Context, attempt models.Attempt) error
}

type AttemptStore struct {
	db *pgxpool.Pool
}

func NewAttemptStore(ctx context.Context) (*AttemptStore, error) {
	db, err := database.NewPool(ctx)
	if err != nil {
		return nil, err
	}
	return &AttemptStore{db: db}, nil
}

func (s *AttemptStore) Health(ctx context.Context) error {
	return s.db.Ping(ctx)
}

func (s *AttemptStore) Insert(ctx context.Context, attempt models.Attempt) error {
	query := `INSERT INTO attempts (address, network, protocol, message, country, city) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := s.db.Exec(ctx, query, attempt.Address, attempt.Network, attempt.Protocol, attempt.Message, attempt.Country, attempt.City)
	if err != nil {
		log.Println("Attempt Store: \nAttempt: ", attempt)
		log.Println(err)
		return err
	}
	return nil
}

func (s *AttemptStore) Update(ctx context.Context, id int) error {
	log.Println("Not implemented")
	return nil
}

func (s *AttemptStore) GetByID(ctx context.Context, id int) (models.Attempt, error) {
	query := `SELECT id, address, network, protocol, message, country, city, created_at FROM attempts WHERE id = $1`
	row := s.db.QueryRow(ctx, query, id)

	var a models.Attempt
	err := row.Scan(&a.ID, &a.Address, &a.Network, &a.Protocol, &a.Message, &a.Country, &a.City, &a.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return models.Attempt{}, fmt.Errorf("attempt not found: %d", id)
		}
		return models.Attempt{}, err
	}
	return a, nil
}

func (s *AttemptStore) GetAll(ctx context.Context) ([]models.Attempt, error) {
	query := `SELECT id, address, network, protocol, message, country, city, created_at FROM attempts ORDER BY created_at DESC`
	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	attempts := make([]models.Attempt, 0)
	for rows.Next() {
		var a models.Attempt
		if err := rows.Scan(&a.ID, &a.Address, &a.Network, &a.Protocol, &a.Message, &a.Country, &a.City, &a.CreatedAt); err != nil {
			return nil, err
		}
		attempts = append(attempts, a)
	}
	return attempts, nil
}

func (s *AttemptStore) DeleteAll(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `DELETE FROM attempts`)
	return err
}

func (s *AttemptStore) DeleteByID(ctx context.Context, id int) error {
	_, err := s.db.Exec(ctx, `DELETE FROM attempts WHERE id = $1`, id)
	return err
}
