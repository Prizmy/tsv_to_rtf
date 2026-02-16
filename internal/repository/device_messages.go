package repository

import (
	"context"

	"biocad/internal/model"
)

// InsertMessages вставляет сообщения в БД
func (r *Repository) InsertMessages(ctx context.Context, messages []model.Message) error {
	for _, m := range messages {
		_, err := r.pool.Exec(ctx, `
			INSERT INTO device_messages (n, mqtt, invid, unit_guid, msg_id, text, context, class, level, area, addr, block, type, bit, invert_bit)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		`,
			m.N, m.Mqtt, m.Invid, m.UnitGUID, m.MsgID, m.Text, m.Context, m.Class, m.Level,
			m.Area, m.Addr, m.Block, m.Type, m.Bit, m.InvertBit,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

// GetMessagesByUnitGUID возвращает все сообщения для unit_guid
func (r *Repository) GetMessagesByUnitGUID(ctx context.Context, unitGUID string) ([]model.Message, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT n, mqtt, invid, unit_guid, msg_id, text, context, class, level, area, addr, block, type, bit, invert_bit
		FROM device_messages WHERE unit_guid = $1 ORDER BY n
	`, unitGUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.Message
	for rows.Next() {
		var m model.Message
		err := rows.Scan(&m.N, &m.Mqtt, &m.Invid, &m.UnitGUID, &m.MsgID, &m.Text, &m.Context, &m.Class, &m.Level,
			&m.Area, &m.Addr, &m.Block, &m.Type, &m.Bit, &m.InvertBit)
		if err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

// UnitGUIDWithPagination результат с пагинацией
type UnitGUIDWithPagination struct {
	Data       []model.Message
	Total      int
	Page       int
	Limit      int
	TotalPages int
}

// GetMessagesByUnitGUIDPaginated возвращает сообщения с пагинацией
func (r *Repository) GetMessagesByUnitGUIDPaginated(ctx context.Context, unitGUID string, page, limit int) (*UnitGUIDWithPagination, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	// Общее количество
	var total int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM device_messages WHERE unit_guid = $1`, unitGUID).Scan(&total)
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT n, mqtt, invid, unit_guid, msg_id, text, context, class, level, area, addr, block, type, bit, invert_bit
		FROM device_messages WHERE unit_guid = $1 ORDER BY n LIMIT $2 OFFSET $3
	`, unitGUID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []model.Message
	for rows.Next() {
		var m model.Message
		err := rows.Scan(&m.N, &m.Mqtt, &m.Invid, &m.UnitGUID, &m.MsgID, &m.Text, &m.Context, &m.Class, &m.Level,
			&m.Area, &m.Addr, &m.Block, &m.Type, &m.Bit, &m.InvertBit)
		if err != nil {
			return nil, err
		}
		data = append(data, m)
	}

	totalPages := (total + limit - 1) / limit
	if totalPages < 1 {
		totalPages = 1
	}

	return &UnitGUIDWithPagination{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, rows.Err()
}
