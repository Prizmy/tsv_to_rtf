package repository

import (
	"context"
	"embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed *.sql
var migrations embed.FS

// Migrate применяет миграции
func (r *Repository) Migrate(ctx context.Context) error {
	entries, err := migrations.ReadDir(".")
	if err != nil {
		return fmt.Errorf("чтение миграций: %w", err)
	}

	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		content, err := migrations.ReadFile(name)
		if err != nil {
			return fmt.Errorf("чтение %s: %w", name, err)
		}

		if _, err := r.pool.Exec(ctx, string(content)); err != nil {
			return fmt.Errorf("миграция %s: %w", name, err)
		}
	}

	return nil
}
