-- Таблица обработанных файлов
CREATE TABLE IF NOT EXISTS processed_files (
    id BIGSERIAL PRIMARY KEY,
    file_path VARCHAR(1024) NOT NULL UNIQUE,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Таблица сообщений устройств
CREATE TABLE IF NOT EXISTS device_messages (
    id BIGSERIAL PRIMARY KEY,
    n INTEGER NOT NULL,
    mqtt VARCHAR(255),
    invid VARCHAR(255),
    unit_guid VARCHAR(64) NOT NULL,
    msg_id VARCHAR(255),
    text TEXT,
    context VARCHAR(255),
    class VARCHAR(50),
    level INTEGER,
    area VARCHAR(100),
    addr VARCHAR(255),
    block VARCHAR(255),
    type VARCHAR(100),
    bit INTEGER,
    invert_bit INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_device_messages_unit_guid ON device_messages(unit_guid);

-- Таблица ошибок парсинга
CREATE TABLE IF NOT EXISTS parse_errors (
    id BIGSERIAL PRIMARY KEY,
    file_path VARCHAR(1024) NOT NULL,
    line_num INTEGER NOT NULL,
    error TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
