package report

import (
	"fmt"
	"os"
	"path/filepath"

	"biocad/internal/parser"
)

// WriteParseErrorsFile создаёт файл с ошибками парсинга
func WriteParseErrorsFile(outputDir, sourceFilename string, errors []parser.ParseError) error {
	base := sourceFilename
	if ext := filepath.Ext(base); ext != "" {
		base = base[:len(base)-len(ext)]
	}
	filename := base + "_parse_errors.txt"
	path := filepath.Join(outputDir, filename)

	var content string
	content += fmt.Sprintf("Ошибки парсинга файла: %s\n\n", sourceFilename)
	for _, e := range errors {
		content += fmt.Sprintf("Строка %d: %s\n", e.LineNum, e.Error)
	}

	return os.WriteFile(path, []byte(content), 0644)
}
