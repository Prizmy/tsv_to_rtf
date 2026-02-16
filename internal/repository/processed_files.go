package repository

import (
	"context"
)

// IsProcessed проверяет, обработан ли файл
func (r *Repository) IsProcessed(ctx context.Context, filePath string) (bool, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM processed_files WHERE file_path = $1`,
		filePath,
	).Scan(&count)
	return count > 0, err
}

// MarkProcessed помечает файл как обработанный
func (r *Repository) MarkProcessed(ctx context.Context, filePath string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO processed_files (file_path) VALUES ($1) ON CONFLICT (file_path) DO NOTHING`,
		filePath,
	)
	return err
}
