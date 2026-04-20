package repository

import (
	"context"
	"database/sql"
	"errors"

	"test-project/internal/domain"
)

type OrderRepository interface {
	Create(ctx context.Context, order *domain.Order) error
	GetByID(ctx context.Context, id int64) (*domain.Order, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
}

type order struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) OrderRepository {
	return &order{db: db}
}

func (r *order) Create(ctx context.Context, order *domain.Order) error {
	query := `
		INSERT INTO orders (status, created_at, updated_at, payload)
		VALUES ($1, $2, $3, $4::jsonb)
		RETURNING id, created_at, updated_at
	`
	var payload interface{}
	if len(order.Payload) > 0 {
		payload = string(order.Payload)
	}
	err := r.db.QueryRowContext(ctx, query,
		order.Status,
		order.CreatedAt,
		order.UpdatedAt,
		payload,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (r *order) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	query := `
		SELECT id, status, created_at, updated_at, payload
		FROM orders
		WHERE id = $1
	`
	var order domain.Order
	var payload []byte
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&order.ID,
		&order.Status,
		&order.CreatedAt,
		&order.UpdatedAt,
		&payload,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	order.Payload = payload
	return &order, nil
}

func (r *order) UpdateStatus(ctx context.Context, id int64, status string) error {
	query := `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`
	result, err := r.db.ExecContext(ctx, query, status, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

var ErrNotFound = errors.New("order not found")
