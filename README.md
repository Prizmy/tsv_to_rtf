Сервис на Go: сканирует `data/input/` на `.tsv`, парсит, пишет в PostgreSQL, генерирует RTF по `unit_guid` в `data/output/`, отдаёт REST API с пагинацией.

---

## Запуск

```bash
docker-compose up -d
go run .
```

Конфиг — `config/config.yaml` (БД, пути input/output, scan_interval, порт API 8080).

---

## API

| Метод | URL |
|-------|-----|
| GET | `/api/unit_guids?page=1&limit=20` |
| GET | `/api/unit_guids/{guid}/messages?page=1&limit=20` |

Параметры `page`, `limit` — пагинация.

---

## Остальное

- **TSV:** таб-разделитель, две строки заголовка, 10 или 15 колонок (`n`, `invid`, `unit_guid`, `msg_id`, `text`, `class`, `level`, `area`, `addr`, …).
- Примеры файлов — в `test/`, копировать в `data/input/`.
