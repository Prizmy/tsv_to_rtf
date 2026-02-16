package scanner

import (
	"context"
	"log"
	"path/filepath"
	"time"

	"biocad/internal/repository"
)

// Scanner периодически сканирует директорию на новые .tsv файлы
type Scanner struct {
	dirPath     string
	interval    time.Duration
	repo        *repository.Repository
	fileChan    chan string
}

// New создаёт новый сканер
func New(dirPath string, intervalSec int, repo *repository.Repository, fileChan chan string) *Scanner {
	return &Scanner{
		dirPath:  dirPath,
		interval: time.Duration(intervalSec) * time.Second,
		repo:     repo,
		fileChan: fileChan,
	}
}

// Run запускает периодическое сканирование
func (s *Scanner) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.scan(ctx)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.scan(ctx)
		}
	}
}

func (s *Scanner) scan(ctx context.Context) {
	entries, err := filepath.Glob(filepath.Join(s.dirPath, "*.tsv"))
	if err != nil {
		log.Printf("[Scanner] Ошибка сканирования %s: %v", s.dirPath, err)
		return
	}

	for _, path := range entries {
		absPath, err := filepath.Abs(path)
		if err != nil {
			log.Printf("[Scanner] Ошибка пути %s: %v", path, err)
			continue
		}
		path = absPath
		processed, err := s.repo.IsProcessed(ctx, path)
		if err != nil {
			log.Printf("[Scanner] Ошибка проверки файла %s: %v", path, err)
			continue
		}
		if processed {
			continue
		}
		processing, err := s.repo.IsProcessing(ctx, path)
		if err != nil {
			log.Printf("[Scanner] Ошибка проверки обработки %s: %v", path, err)
			continue
		}
		if processing {
			continue
		}

		select {
		case s.fileChan <- path:
			log.Printf("[Scanner] Найден новый файл: %s", path)
		case <-ctx.Done():
			return
		default:
			log.Printf("[Scanner] Очередь переполнена, файл %s будет обработан позже", path)
		}
	}
}
