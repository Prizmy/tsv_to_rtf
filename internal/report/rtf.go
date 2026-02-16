package report

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"biocad/internal/model"
)

// GenerateRTF создаёт RTF файл с данными по unit_guid
func GenerateRTF(outputDir, unitGUID string, messages []model.Message, parseErrors []string) (string, error) {
	safeName := strings.ReplaceAll(unitGUID, "/", "_")
	safeName = strings.ReplaceAll(safeName, "\\", "_")
	safeName = strings.ReplaceAll(safeName, ":", "_")
	filename := safeName + ".rtf"
	path := filepath.Join(outputDir, filename)

	content := buildRTFContent(unitGUID, messages, parseErrors)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", err
	}

	return path, nil
}

func buildRTFContent(unitGUID string, messages []model.Message, parseErrors []string) string {
	s := `{\rtf1\ansi\deff0
{\fonttbl{\f0\fswiss Arial;}}
\f0\fs24
`

	s += fmt.Sprintf("\\b Unit GUID: %s\\b0\\par\\par\n", escapeRTF(unitGUID))

	if len(parseErrors) > 0 {
		s += fmt.Sprintf("\\b %s\\b0\\par\n", escapeRTF("Ошибки парсинга:"))
		for _, e := range parseErrors {
			s += fmt.Sprintf("- %s\\par\n", escapeRTF(e))
		}
		s += "\\par\n"
	}

	if len(messages) > 0 {
		s += fmt.Sprintf("\\b %s\\b0\\par\n", escapeRTF("Сообщения устройств:"))
		cellWidth := 900
		var cellx string
		for i := 1; i <= 15; i++ {
			cellx += fmt.Sprintf("\\cellx%d", cellWidth*i)
		}
		s += "\\trowd\\trgaph108\\trleft-108\n" + cellx + "\n"
		s += "\\b n\\b0\\cell \\b mqtt\\b0\\cell \\b invid\\b0\\cell \\b unit_guid\\b0\\cell \\b msg_id\\b0\\cell \\b text\\b0\\cell \\b context\\b0\\cell \\b class\\b0\\cell \\b level\\b0\\cell \\b area\\b0\\cell \\b addr\\b0\\cell \\b block\\b0\\cell \\b type\\b0\\cell \\b bit\\b0\\cell \\b invert_bit\\b0\\cell \\row\n"

		for _, m := range messages {
			bitStr := ""
			if m.Bit != nil {
				bitStr = fmt.Sprintf("%d", *m.Bit)
			}
			invBitStr := ""
			if m.InvertBit != nil {
				invBitStr = fmt.Sprintf("%d", *m.InvertBit)
			}
			row := fmt.Sprintf("%d", m.N) + "\\cell "
			row += escapeRTF(m.Mqtt) + "\\cell "
			row += escapeRTF(m.Invid) + "\\cell "
			row += escapeRTF(m.UnitGUID) + "\\cell "
			row += escapeRTF(m.MsgID) + "\\cell "
			row += escapeRTF(m.Text) + "\\cell "
			row += escapeRTF(m.Context) + "\\cell "
			row += escapeRTF(m.Class) + "\\cell "
			row += fmt.Sprintf("%d", m.Level) + "\\cell "
			row += escapeRTF(m.Area) + "\\cell "
			row += escapeRTF(m.Addr) + "\\cell "
			row += escapeRTF(m.Block) + "\\cell "
			row += escapeRTF(m.Type) + "\\cell "
			row += bitStr + "\\cell "
			row += invBitStr + "\\cell \\row\n"
			s += row
		}
	}

	s += "}"
	return s
}

func escapeRTF(s string) string {
	var result string
	for _, r := range s {
		if r < 128 && r != '\\' && r != '{' && r != '}' {
			result += string(r)
		} else {
			result += fmt.Sprintf("\\u%d?", r)
		}
	}
	return result
}
