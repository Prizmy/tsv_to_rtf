package repository

import (
	"context"

	"biocad/internal/parser"
)

// InsertParseErrors вставляет ошибки парсинга в БД
func (r *Repository) InsertParseErrors(ctx context.Context, filePath string, errors []parser.ParseError) error {
	for _, e := range errors {
		_, err := r.pool.Exec(ctx, `
			INSERT INTO parse_errors (file_path, line_num, error) VALUES ($1, $2, $3)
		`, filePath, e.LineNum, e.Error)
		if err != nil {
			return err
		}
	}
	return nil
}

// GetParseErrorsByFile возвращает ошибки парсинга для файла
func (r *Repository) GetParseErrorsByFile(ctx context.Context, filePath string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT line_num, error FROM parse_errors WHERE file_path = $1 ORDER BY line_num`, filePath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var lineNum int
		var errText string
		if err := rows.Scan(&lineNum, &errText); err != nil {
			return nil, err
		}
		result = append(result, errText)
	}
	return result, rows.Err()
}
