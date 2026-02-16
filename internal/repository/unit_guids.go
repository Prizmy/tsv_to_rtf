package repository

import (
	"context"
)

// GetUnitGUIDsPaginated возвращает список уникальных unit_guid с пагинацией
func (r *Repository) GetUnitGUIDsPaginated(ctx context.Context, page, limit int) ([]string, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	var total int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(DISTINCT unit_guid) FROM device_messages`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT unit_guid FROM device_messages ORDER BY unit_guid LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var guids []string
	for rows.Next() {
		var g string
		if err := rows.Scan(&g); err != nil {
			return nil, 0, err
		}
		guids = append(guids, g)
	}
	return guids, total, rows.Err()
}
