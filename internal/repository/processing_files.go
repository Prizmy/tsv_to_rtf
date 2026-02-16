package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// TryClaimProcessing пытается занять файл для обработки. Возвращает true, если файл успешно занят.
// Защищает от дублирования при гонке между воркерами.
func (r *Repository) TryClaimProcessing(ctx context.Context, filePath string) (bool, error) {
	var claimed string
	err := r.pool.QueryRow(ctx,
		`INSERT INTO processing_files (file_path) VALUES ($1) ON CONFLICT (file_path) DO NOTHING RETURNING file_path`,
		filePath,
	).Scan(&claimed)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil // другой воркер уже обрабатывает
		}
		return false, err
	}
	return true, nil
}

// ReleaseProcessing снимает файл с обработки (после завершения или при ошибке)
func (r *Repository) ReleaseProcessing(ctx context.Context, filePath string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM processing_files WHERE file_path = $1`, filePath)
	return err
}

// IsProcessing проверяет, обрабатывается ли файл в данный момент
func (r *Repository) IsProcessing(ctx context.Context, filePath string) (bool, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM processing_files WHERE file_path = $1`,
		filePath,
	).Scan(&count)
	return count > 0, err
}
