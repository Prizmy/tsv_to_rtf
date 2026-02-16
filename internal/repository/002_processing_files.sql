-- Таблица файлов в обработке (защита от дублирования при гонке)
CREATE TABLE IF NOT EXISTS processing_files (
    file_path VARCHAR(1024) PRIMARY KEY,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
