package impor

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

type rawRow struct {
	Baris  int
	Values map[string]string
}

func parseFile(filename string, data []byte, expectedColumns []string) ([]rawRow, error) {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	switch ext {
	case ".xlsx":
		return parseXLSX(data, expectedColumns)
	case ".csv":
		return parseCSV(data, expectedColumns)
	default:
		return nil, &ValidationError{Field: "file", Message: "Format file harus .xlsx atau .csv."}
	}
}

func parseXLSX(data []byte, expectedColumns []string) ([]rawRow, error) {
	if len(data) == 0 {
		return nil, ErrInvalidFile
	}
	if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return nil, &ValidationError{Field: "file", Message: "Isi file bukan XLSX yang valid."}
	}
	zipReader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, &ValidationError{Field: "file", Message: "Isi file bukan XLSX yang valid."}
	}
	for _, entry := range zipReader.File {
		if strings.Contains(strings.ToLower(entry.Name), "vbaproject.bin") {
			return nil, &ValidationError{Field: "file", Message: "File bermakro tidak diizinkan."}
		}
	}

	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, &ValidationError{Field: "file", Message: "Isi file bukan XLSX yang valid."}
	}
	defer func() { _ = file.Close() }()

	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return nil, &ValidationError{Field: "file", Message: "File tidak memiliki sheet."}
	}
	sheet := sheets[0]
	rows, err := file.GetRows(sheet)
	if err != nil {
		return nil, &ValidationError{Field: "file", Message: "Sheet tidak dapat dibaca."}
	}
	rows = trimTrailingEmptyRows(rows)
	if len(rows) == 0 {
		return nil, &ValidationError{Field: "file", Message: "File tidak memiliki baris header."}
	}

	dataRows := 0
	for i := 1; i < len(rows); i++ {
		if !isBlankRow(rows[i]) {
			dataRows++
		}
	}
	if dataRows > MaxRows {
		return nil, &ValidationError{Field: "file", Message: fmt.Sprintf("Jumlah baris data maksimal %d.", MaxRows)}
	}

	maxCols := len(expectedColumns)
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}
	for r := range rows {
		for c := 0; c < maxCols; c++ {
			cell, coordErr := excelize.CoordinatesToCellName(c+1, r+1)
			if coordErr != nil {
				continue
			}
			formula, formulaErr := file.GetCellFormula(sheet, cell)
			if formulaErr != nil {
				return nil, &ValidationError{Field: "file", Message: "Sheet tidak dapat dibaca."}
			}
			if strings.TrimSpace(formula) != "" {
				return nil, &ValidationError{Field: "file", Message: fmt.Sprintf("Baris %d berisi formula; hanya nilai statis yang diizinkan.", r+1)}
			}
		}
	}

	return mapRows(rows, expectedColumns)
}

func parseCSV(data []byte, expectedColumns []string) ([]rawRow, error) {
	if len(data) == 0 {
		return nil, ErrInvalidFile
	}
	if !utf8.Valid(data) {
		return nil, &ValidationError{Field: "file", Message: "File CSV harus berenkode UTF-8 yang valid."}
	}
	text := strings.TrimPrefix(string(data), "\ufeff")
	if strings.ContainsRune(text, '\x00') {
		return nil, ErrInvalidFile
	}
	reader := csv.NewReader(strings.NewReader(text))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		var parseErr *csv.ParseError
		if errors.As(err, &parseErr) {
			return nil, &ValidationError{Field: "file", Message: fmt.Sprintf("Format CSV tidak valid pada baris %d.", parseErr.Line)}
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, ErrInvalidFile
		}
		return nil, &ValidationError{Field: "file", Message: "Format CSV tidak valid."}
	}
	rows = trimTrailingEmptyRows(rows)
	if len(rows) == 0 {
		return nil, &ValidationError{Field: "file", Message: "File tidak memiliki baris header."}
	}
	dataRows := 0
	for i := 1; i < len(rows); i++ {
		if !isBlankRow(rows[i]) {
			dataRows++
		}
	}
	if dataRows > MaxRows {
		return nil, &ValidationError{Field: "file", Message: fmt.Sprintf("Jumlah baris data maksimal %d.", MaxRows)}
	}
	return mapRows(rows, expectedColumns)
}

func mapRows(rows [][]string, expectedColumns []string) ([]rawRow, error) {
	headerRow := rows[0]
	headerIndex := make(map[string]int, len(expectedColumns))
	for index, raw := range headerRow {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		if _, exists := headerIndex[name]; exists {
			return nil, &ValidationError{Field: "file", Message: fmt.Sprintf("Kolom %s duplikat pada header.", name)}
		}
		headerIndex[name] = index
	}
	var missing []string
	for _, column := range expectedColumns {
		if _, exists := headerIndex[column]; !exists {
			missing = append(missing, column)
		}
	}
	if len(missing) > 0 {
		return nil, &ValidationError{Field: "file", Message: "Kolom wajib tidak ditemukan: " + strings.Join(missing, ", ") + "."}
	}

	parsed := make([]rawRow, 0, len(rows)-1)
	for rowIndex := 1; rowIndex < len(rows); rowIndex++ {
		row := rows[rowIndex]
		if isBlankRow(row) {
			continue
		}
		values := make(map[string]string, len(expectedColumns))
		for _, column := range expectedColumns {
			columnIndex := headerIndex[column]
			if columnIndex < len(row) {
				values[column] = strings.TrimSpace(row[columnIndex])
			} else {
				values[column] = ""
			}
		}
		parsed = append(parsed, rawRow{Baris: rowIndex + 1, Values: values})
	}
	if len(parsed) == 0 {
		return nil, &ValidationError{Field: "file", Message: "File tidak memiliki baris data."}
	}
	return parsed, nil
}

func trimTrailingEmptyRows(rows [][]string) [][]string {
	for len(rows) > 0 && isBlankRow(rows[len(rows)-1]) {
		rows = rows[:len(rows)-1]
	}
	return rows
}

func isBlankRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}
