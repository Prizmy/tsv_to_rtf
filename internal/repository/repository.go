package repository

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository слой доступа к данным
type Repository struct {
	pool *pgxpool.Pool
}

// New создаёт новый репозиторий
func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}
