package processor

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"biocad/internal/model"
	"biocad/internal/parser"
	"biocad/internal/report"
	"biocad/internal/repository"
)

// Processor обрабатывает TSV файлы
type Processor struct {
	repo      *repository.Repository
	outputDir string
}

// New создаёт процессор
func New(repo *repository.Repository, outputDir string) *Processor {
	return &Processor{repo: repo, outputDir: outputDir}
}

// Process обрабатывает один файл: парсит, сохраняет в БД, генерирует отчёты, помечает обработанным
func (p *Processor) Process(ctx context.Context, filePath string) error {
	claimed, err := p.repo.TryClaimProcessing(ctx, filePath)
	if err != nil {
		return err
	}
	if !claimed {
		return nil // другой воркер уже обрабатывает
	}
	defer func() {
		_ = p.repo.ReleaseProcessing(ctx, filePath)
	}()

	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	result, err := parser.ParseTSV(f, filePath)
	if err != nil {
		return err
	}

	if len(result.Messages) > 0 {
		if err := p.repo.InsertMessages(ctx, result.Messages); err != nil {
			return err
		}
		log.Printf("[Processor] Записано %d сообщений из %s", len(result.Messages), filePath)
	}

	if len(result.Errors) > 0 {
		if err := p.repo.InsertParseErrors(ctx, filePath, result.Errors); err != nil {
			return err
		}
		log.Printf("[Processor] Записано %d ошибок парсинга из %s", len(result.Errors), filePath)
		if err := report.WriteParseErrorsFile(p.outputDir, filepath.Base(filePath), result.Errors); err != nil {
			log.Printf("[Processor] Ошибка записи файла ошибок: %v", err)
		}
	}

	unitGUIDs := uniqueUnitGUIDs(result.Messages)
	parseErrStrs := make([]string, len(result.Errors))
	for i, e := range result.Errors {
		parseErrStrs[i] = e.Error
	}

	for _, guid := range unitGUIDs {
		msgs, err := p.repo.GetMessagesByUnitGUID(ctx, guid)
		if err != nil {
			log.Printf("[Processor] Ошибка получения сообщений для %s: %v", guid, err)
			continue
		}
		reportPath, err := report.GenerateRTF(p.outputDir, guid, msgs, parseErrStrs)
		if err != nil {
			log.Printf("[Processor] Ошибка генерации отчёта для %s: %v", guid, err)
			continue
		}
		log.Printf("[Processor] Создан отчёт: %s", reportPath)
	}

	if err := p.repo.MarkProcessed(ctx, filePath); err != nil {
		return err
	}

	return nil
}

func uniqueUnitGUIDs(messages []model.Message) []string {
	seen := make(map[string]bool)
	var result []string
	for _, m := range messages {
		if !seen[m.UnitGUID] {
			seen[m.UnitGUID] = true
			result = append(result, m.UnitGUID)
		}
	}
	return result
}
