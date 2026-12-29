package export

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
)

const (
	FormatXLSX = "xlsx"
	FormatCSV  = "csv"
	FormatPDF  = "pdf"
)

var ErrFormat = errors.New("format ekspor tidak didukung")

type Ringkasan struct {
	Label string
	Nilai string
}

type Tabel struct {
	Nama  string
	Kolom []string
	Baris [][]any
}

type Document struct {
	Judul     string
	Subjudul  []string
	Ringkasan []Ringkasan
	Tabel     []Tabel
}

func Render(format string, doc Document) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case FormatXLSX:
		return renderXLSX(doc)
	case FormatCSV:
		return renderCSV(doc)
	case FormatPDF:
		return renderPDF(doc)
	default:
		return nil, ErrFormat
	}
}

func renderCSV(doc Document) ([]byte, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	write := func(row ...string) error { return writer.Write(row) }
	if err := write(doc.Judul); err != nil {
		return nil, fmt.Errorf("menulis csv: %w", err)
	}
	for _, line := range doc.Subjudul {
		if err := write(line); err != nil {
			return nil, fmt.Errorf("menulis csv: %w", err)
		}
	}
	if len(doc.Ringkasan) > 0 {
		if err := write(""); err != nil {
			return nil, fmt.Errorf("menulis csv: %w", err)
		}
		if err := write("Ringkasan", "Nilai"); err != nil {
			return nil, fmt.Errorf("menulis csv: %w", err)
		}
		for _, item := range doc.Ringkasan {
			if err := write(item.Label, item.Nilai); err != nil {
				return nil, fmt.Errorf("menulis csv: %w", err)
			}
		}
	}
	for _, tabel := range doc.Tabel {
		if err := write(""); err != nil {
			return nil, fmt.Errorf("menulis csv: %w", err)
		}
		if err := write(tabel.Nama); err != nil {
			return nil, fmt.Errorf("menulis csv: %w", err)
		}
		if err := write(tabel.Kolom...); err != nil {
			return nil, fmt.Errorf("menulis csv: %w", err)
		}
		for _, row := range tabel.Baris {
			cells := make([]string, len(row))
			for i, cell := range row {
				cells[i] = csvCell(cell)
			}
			if err := write(cells...); err != nil {
				return nil, fmt.Errorf("menulis csv: %w", err)
			}
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, fmt.Errorf("menulis csv: %w", err)
	}
	return buf.Bytes(), nil
}

func sanitizeCSVCell(value string) string {
	if value == "" {
		return value
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}

func csvCell(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return sanitizeCSVCell(typed)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(typed)
	default:
		return fmt.Sprint(typed)
	}
}

func renderXLSX(doc Document) ([]byte, error) {
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()

	headerStyle, err := file.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#E5E7EB"}},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	if err != nil {
		return nil, fmt.Errorf("menyiapkan style xlsx: %w", err)
	}

	ringkasanSheet := "Ringkasan"
	if err := file.SetSheetName("Sheet1", ringkasanSheet); err != nil {
		return nil, fmt.Errorf("menyiapkan sheet ringkasan: %w", err)
	}
	setCell := func(sheet, cell string, value any) error {
		if value == nil {
			value = ""
		}
		return file.SetCellValue(sheet, cell, value)
	}
	if err := setCell(ringkasanSheet, "A1", doc.Judul); err != nil {
		return nil, fmt.Errorf("menulis judul xlsx: %w", err)
	}
	_ = file.SetCellStyle(ringkasanSheet, "A1", "A1", headerStyle)
	row := 2
	for _, line := range doc.Subjudul {
		if err := setCell(ringkasanSheet, fmt.Sprintf("A%d", row), line); err != nil {
			return nil, fmt.Errorf("menulis subjudul xlsx: %w", err)
		}
		row++
	}
	if len(doc.Ringkasan) > 0 {
		row++
		if err := setCell(ringkasanSheet, fmt.Sprintf("A%d", row), "Ringkasan"); err != nil {
			return nil, fmt.Errorf("menulis ringkasan xlsx: %w", err)
		}
		if err := setCell(ringkasanSheet, fmt.Sprintf("B%d", row), "Nilai"); err != nil {
			return nil, fmt.Errorf("menulis ringkasan xlsx: %w", err)
		}
		_ = file.SetCellStyle(ringkasanSheet, fmt.Sprintf("A%d", row), fmt.Sprintf("B%d", row), headerStyle)
		row++
		for _, item := range doc.Ringkasan {
			if err := setCell(ringkasanSheet, fmt.Sprintf("A%d", row), item.Label); err != nil {
				return nil, fmt.Errorf("menulis ringkasan xlsx: %w", err)
			}
			if err := setCell(ringkasanSheet, fmt.Sprintf("B%d", row), item.Nilai); err != nil {
				return nil, fmt.Errorf("menulis ringkasan xlsx: %w", err)
			}
			row++
		}
	}
	_ = file.SetColWidth(ringkasanSheet, "A", "A", 34)
	_ = file.SetColWidth(ringkasanSheet, "B", "B", 50)

	usedNames := map[string]struct{}{ringkasanSheet: {}}
	for i, tabel := range doc.Tabel {
		sheet := sheetName(tabel.Nama, i, usedNames)
		if _, err := file.NewSheet(sheet); err != nil {
			return nil, fmt.Errorf("membuat sheet xlsx: %w", err)
		}
		for col, kolom := range tabel.Kolom {
			name, _ := excelize.CoordinatesToCellName(col+1, 1)
			if err := setCell(sheet, name, kolom); err != nil {
				return nil, fmt.Errorf("menulis header xlsx: %w", err)
			}
			width := float64(utf8.RuneCountInString(kolom) + 2)
			for _, baris := range tabel.Baris {
				if col < len(baris) {
					length := float64(utf8.RuneCountInString(csvCell(baris[col])) + 2)
					if length > width {
						width = length
					}
				}
			}
			if width < 12 {
				width = 12
			}
			if width > 50 {
				width = 50
			}
			colName, _ := excelize.ColumnNumberToName(col + 1)
			_ = file.SetColWidth(sheet, colName, colName, width)
		}
		if len(tabel.Kolom) > 0 {
			lastCol, _ := excelize.CoordinatesToCellName(len(tabel.Kolom), 1)
			_ = file.SetCellStyle(sheet, "A1", lastCol, headerStyle)
		}
		for r, baris := range tabel.Baris {
			for col, value := range baris {
				name, _ := excelize.CoordinatesToCellName(col+1, r+2)
				if err := setCell(sheet, name, value); err != nil {
					return nil, fmt.Errorf("menulis baris xlsx: %w", err)
				}
			}
		}
	}
	file.SetActiveSheet(0)
	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("menulis xlsx: %w", err)
	}
	return buffer.Bytes(), nil
}

func sheetName(raw string, index int, used map[string]struct{}) string {
	name := strings.TrimSpace(raw)
	if name == "" {
		name = fmt.Sprintf("Tabel %d", index+1)
	}
	replacer := strings.NewReplacer("/", "-", "\\", "-", "?", "", "*", "", "[", "(", "]", ")", ":", "-")
	name = replacer.Replace(name)
	if utf8.RuneCountInString(name) > 31 {
		name = string([]rune(name)[:31])
	}
	candidate := name
	for suffix := 2; ; suffix++ {
		if _, exists := used[candidate]; !exists {
			used[candidate] = struct{}{}
			return candidate
		}
		suffixText := fmt.Sprintf(" %d", suffix)
		base := name
		if utf8.RuneCountInString(base)+len(suffixText) > 31 {
			base = string([]rune(base)[:31-len(suffixText)])
		}
		candidate = base + suffixText
	}
}

func renderPDF(doc Document) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.SetAutoPageBreak(true, 12)
	pdf.AddPage()

	writeLine := func(text string, size float64, style string) {
		pdf.SetFont("Helvetica", style, size)
		pdf.MultiCell(0, 5, cleanPDFText(text), "", "L", false)
	}
	writeLine(doc.Judul, 14, "B")
	for _, line := range doc.Subjudul {
		writeLine(line, 9, "")
	}
	if len(doc.Ringkasan) > 0 {
		pdf.Ln(2)
		pdf.SetFont("Helvetica", "B", 10)
		pdf.Cell(0, 5, "Ringkasan")
		pdf.Ln(5)
		pdf.SetFont("Helvetica", "", 9)
		labelWidth := 65.0
		for _, item := range doc.Ringkasan {
			pdf.SetFont("Helvetica", "B", 9)
			pdf.CellFormat(labelWidth, 5, cleanPDFText(item.Label), "1", 0, "L", false, 0, "")
			pdf.SetFont("Helvetica", "", 9)
			pdf.CellFormat(0, 5, cleanPDFText(item.Nilai), "1", 1, "L", false, 0, "")
		}
	}
	for _, tabel := range doc.Tabel {
		pdf.AddPage()
		pdf.SetFont("Helvetica", "B", 11)
		pdf.Cell(0, 6, cleanPDFText(tabel.Nama))
		pdf.Ln(7)
		writePDFTable(pdf, tabel)
	}
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("menulis pdf: %w", err)
	}
	return buf.Bytes(), nil
}

func writePDFTable(pdf *fpdf.Fpdf, tabel Tabel) {
	if len(tabel.Kolom) == 0 {
		return
	}
	pageWidth, _ := pdf.GetPageSize()
	left, _, right, _ := pdf.GetMargins()
	usable := pageWidth - left - right
	colWidth := usable / float64(len(tabel.Kolom))
	rowHeight := 6.0

	writeHeader := func() {
		pdf.SetFont("Helvetica", "B", 8)
		pdf.SetFillColor(229, 231, 235)
		pdf.SetX(left)
		for _, kolom := range tabel.Kolom {
			pdf.CellFormat(colWidth, rowHeight, fitPDFText(pdf, kolom, colWidth-2), "1", 0, "L", true, 0, "")
		}
		pdf.Ln(rowHeight)
		pdf.SetFont("Helvetica", "", 8)
	}
	writeHeader()
	if len(tabel.Baris) == 0 {
		pdf.SetX(left)
		pdf.CellFormat(usable, rowHeight, "Tidak ada data.", "1", 1, "L", false, 0, "")
		return
	}
	for _, baris := range tabel.Baris {
		if pdf.GetY()+rowHeight > 200 {
			pdf.AddPage()
			writeHeader()
		}
		pdf.SetX(left)
		for col := 0; col < len(tabel.Kolom); col++ {
			value := ""
			if col < len(baris) {
				value = displayCell(baris[col])
			}
			pdf.CellFormat(colWidth, rowHeight, fitPDFText(pdf, value, colWidth-2), "1", 0, "L", false, 0, "")
		}
		pdf.Ln(rowHeight)
	}
}

func displayCell(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case int64:
		return formatAngka(typed)
	case int:
		return formatAngka(int64(typed))
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case string:
		return typed
	default:
		return fmt.Sprint(typed)
	}
}

func formatAngka(value int64) string {
	raw := strconv.FormatInt(value, 10)
	negative := strings.HasPrefix(raw, "-")
	if negative {
		raw = raw[1:]
	}
	var builder strings.Builder
	if negative {
		builder.WriteByte('-')
	}
	for i, digit := range raw {
		if i > 0 && (len(raw)-i)%3 == 0 {
			builder.WriteByte('.')
		}
		builder.WriteRune(digit)
	}
	return builder.String()
}

func cleanPDFText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", " ")
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "\r", " ")
	return strings.Map(func(r rune) rune {
		if r == '\t' {
			return ' '
		}
		if r < 32 || r > 255 {
			return '?'
		}
		return r
	}, text)
}

func fitPDFText(pdf *fpdf.Fpdf, text string, width float64) string {
	text = cleanPDFText(text)
	if width <= 0 || pdf.GetStringWidth(text) <= width {
		return text
	}
	ellipsis := "..."
	for len(text) > 0 {
		runes := []rune(text)
		text = string(runes[:len(runes)-1])
		if pdf.GetStringWidth(text+ellipsis) <= width {
			return text + ellipsis
		}
	}
	return ellipsis
}
