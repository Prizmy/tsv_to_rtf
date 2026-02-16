package model

// ProcessedFile — запись об обработанном файле
type ProcessedFile struct {
	ID        int64  `db:"id"`
	FilePath  string `db:"file_path"`
	ProcessedAt string `db:"processed_at"`
}
