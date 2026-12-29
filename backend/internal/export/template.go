package export

import (
	"fmt"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

const (
	templateDataSheet     = "Data"
	templateExampleSheet  = "Contoh"
	templateGuidanceSheet = "Petunjuk"
)

type Template struct {
	Sheet    string
	Kolom    []string
	Contoh   []any
	Petunjuk []string
}

func RenderTemplate(t Template) ([]byte, error) {
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()

	sheet := t.Sheet
	if sheet == "" {
		sheet = templateDataSheet
	}
	if err := file.SetSheetName("Sheet1", sheet); err != nil {
		return nil, fmt.Errorf("menyiapkan sheet template: %w", err)
	}

	headerStyle, err := file.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#E5E7EB"}},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		return nil, fmt.Errorf("menyiapkan style template: %w", err)
	}

	writeHeader := func(targetSheet string) error {
		for col, kolom := range t.Kolom {
			cell, err := excelize.CoordinatesToCellName(col+1, 1)
			if err != nil {
				return err
			}
			if err := file.SetCellValue(targetSheet, cell, kolom); err != nil {
				return err
			}
			width := float64(utf8.RuneCountInString(kolom) + 4)
			if width < 14 {
				width = 14
			}
			if width > 50 {
				width = 50
			}
			colName, _ := excelize.ColumnNumberToName(col + 1)
			_ = file.SetColWidth(targetSheet, colName, colName, width)
		}
		if len(t.Kolom) > 0 {
			lastCol, _ := excelize.CoordinatesToCellName(len(t.Kolom), 1)
			_ = file.SetCellStyle(targetSheet, "A1", lastCol, headerStyle)
		}
		return nil
	}

	if err := writeHeader(sheet); err != nil {
		return nil, fmt.Errorf("menulis header template: %w", err)
	}
	_ = file.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		YSplit:      1,
		TopLeftCell: "A2",
		ActivePane:  "bottomLeft",
	})

	if len(t.Contoh) > 0 {
		if _, err := file.NewSheet(templateExampleSheet); err != nil {
			return nil, fmt.Errorf("membuat sheet contoh: %w", err)
		}
		for col, kolom := range t.Kolom {
			cell, _ := excelize.CoordinatesToCellName(col+1, 1)
			if err := file.SetCellValue(templateExampleSheet, cell, kolom); err != nil {
				return nil, fmt.Errorf("menulis header contoh: %w", err)
			}
			if col < len(t.Contoh) {
				valueCell, _ := excelize.CoordinatesToCellName(col+1, 2)
				if err := file.SetCellValue(templateExampleSheet, valueCell, t.Contoh[col]); err != nil {
					return nil, fmt.Errorf("menulis contoh: %w", err)
				}
			}
		}
		if len(t.Kolom) > 0 {
			lastCol, _ := excelize.CoordinatesToCellName(len(t.Kolom), 1)
			_ = file.SetCellStyle(templateExampleSheet, "A1", lastCol, headerStyle)
		}
		for col := range t.Kolom {
			colName, _ := excelize.ColumnNumberToName(col + 1)
			_ = file.SetColWidth(templateExampleSheet, colName, colName, 18)
		}
	}

	if len(t.Petunjuk) > 0 {
		if _, err := file.NewSheet(templateGuidanceSheet); err != nil {
			return nil, fmt.Errorf("membuat sheet petunjuk: %w", err)
		}
		for row, line := range t.Petunjuk {
			cell, _ := excelize.CoordinatesToCellName(1, row+1)
			if err := file.SetCellValue(templateGuidanceSheet, cell, line); err != nil {
				return nil, fmt.Errorf("menulis petunjuk: %w", err)
			}
		}
		_ = file.SetColWidth(templateGuidanceSheet, "A", "A", 90)
	}

	file.SetActiveSheet(0)
	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("menulis template xlsx: %w", err)
	}
	return buffer.Bytes(), nil
}
