package model

// ParseError — ошибка парсинга файла
type ParseError struct {
	ID          int64  `db:"id"`
	FilePath    string `db:"file_path"`
	LineNum     int    `db:"line_num"`
	Error       string `db:"error"`
	CreatedAt   string `db:"created_at"`
}
