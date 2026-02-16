package parser

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"biocad/internal/model"
)

// ParseResult результат парсинга TSV файла
type ParseResult struct {
	Messages []model.Message
	Errors   []ParseError
}

// ParseError ошибка на конкретной строке
type ParseError struct {
	LineNum int
	Error   string
}

// ParseTSV парсит TSV файл и возвращает сообщения и ошибки
func ParseTSV(r io.Reader, filename string) (*ParseResult, error) {
	reader := csv.NewReader(r)
	reader.Comma = '\t'
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	var result ParseResult
	lineNum := 0

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		lineNum++

		if err != nil {
			result.Errors = append(result.Errors, ParseError{LineNum: lineNum, Error: err.Error()})
			continue
		}

		if len(record) > 0 {
			first := record[0]
			if first == "n" || first == "#номер" || first == "" {
				continue
			}
			if len(record) >= 4 && record[3] == "unit_guid" {
				continue
			}
		}

		msg, err := parseRecord(record, lineNum)
		if err != nil {
			result.Errors = append(result.Errors, ParseError{LineNum: lineNum, Error: err.Error()})
			continue
		}

		result.Messages = append(result.Messages, msg)
	}

	return &result, nil
}

func parseRecord(record []string, lineNum int) (model.Message, error) {
	if len(record) < 4 {
		return model.Message{}, fmt.Errorf("недостаточно колонок: ожидается минимум 4, получено %d", len(record))
	}

	record = normalizeRecord(record)

	msg := model.Message{}

	if v := record[model.TSVColN]; v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return model.Message{}, fmt.Errorf("неверный формат n: %s", v)
		}
		msg.N = n
	}

	msg.Mqtt = getStr(record, model.TSVColMqtt)
	msg.Invid = getStr(record, model.TSVColInvid)
	msg.UnitGUID = getStr(record, model.TSVColUnitGUID)
	msg.MsgID = getStr(record, model.TSVColMsgID)
	msg.Text = getStr(record, model.TSVColText)
	msg.Context = getStr(record, model.TSVColContext)
	msg.Class = getStr(record, model.TSVColClass)
	msg.Area = getStr(record, model.TSVColArea)
	msg.Addr = getStr(record, model.TSVColAddr)
	msg.Block = getStr(record, model.TSVColBlock)
	msg.Type = getStr(record, model.TSVColType)

	if v := getStr(record, model.TSVColLevel); v != "" {
		level, err := strconv.Atoi(v)
		if err == nil {
			msg.Level = level
		}
	}

	if v := getStr(record, model.TSVColBit); v != "" {
		bit, err := strconv.Atoi(v)
		if err == nil {
			msg.Bit = &bit
		}
	}

	if v := getStr(record, model.TSVColInvertBit); v != "" {
		inv, err := strconv.Atoi(v)
		if err == nil {
			msg.InvertBit = &inv
		}
	}

	return msg, nil
}

func getStr(record []string, idx int) string {
	if idx >= len(record) {
		return ""
	}
	return record[idx]
}

func normalizeRecord(record []string) []string {
	if len(record) >= model.TSVColCount {
		return record
	}
	if len(record) == 10 {
		result := make([]string, model.TSVColCount)
		result[model.TSVColN] = record[0]
		result[model.TSVColMqtt] = ""
		result[model.TSVColInvid] = record[1]
		result[model.TSVColUnitGUID] = record[2]
		result[model.TSVColMsgID] = record[3]
		result[model.TSVColText] = record[4]
		result[model.TSVColContext] = ""
		result[model.TSVColClass] = record[5]
		result[model.TSVColLevel] = record[6]
		result[model.TSVColArea] = record[7]
		result[model.TSVColAddr] = record[8]
		return result
	}
	result := make([]string, model.TSVColCount)
	copy(result, record)
	return result
}
