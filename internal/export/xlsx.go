package export

import (
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

func WriteXLSX(w io.Writer, t Table) error {
	f := excelize.NewFile()
	defer f.Close()

	const sheet = "Отчёт"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return err
	}

	titleStyle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}})
	headStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"DDEBF7"}},
		Border:    borders(),
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	cellStyle, _ := f.NewStyle(&excelize.Style{Border: borders()})
	moneyFmt := `#,##0 "₽"`
	moneyStyle, _ := f.NewStyle(&excelize.Style{Border: borders(), CustomNumFmt: &moneyFmt})

	f.SetCellValue(sheet, "A1", t.Title)
	f.SetCellStyle(sheet, "A1", "A1", titleStyle)
	f.SetCellValue(sheet, "A2", t.Caption)
	f.SetCellValue(sheet, "A3", generated())

	const first = 5
	widths := make([]int, len(t.Headers))
	for c, h := range t.Headers {
		cell, _ := excelize.CoordinatesToCellName(c+1, first)
		f.SetCellValue(sheet, cell, h)
		f.SetCellStyle(sheet, cell, cell, headStyle)
		widths[c] = utf8.RuneCountInString(h)
	}
	for r, row := range t.Rows {
		for c, text := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, first+1+r)
			if n, money, ok := number(text); ok {
				f.SetCellValue(sheet, cell, n)
				if money {
					f.SetCellStyle(sheet, cell, cell, moneyStyle)
				} else {
					f.SetCellStyle(sheet, cell, cell, cellStyle)
				}
			} else {
				f.SetCellValue(sheet, cell, text)
				f.SetCellStyle(sheet, cell, cell, cellStyle)
			}
			if c < len(widths) {
				widths[c] = max(widths[c], utf8.RuneCountInString(text))
			}
		}
	}

	for c, wd := range widths {
		col, _ := excelize.ColumnNumberToName(c + 1)
		f.SetColWidth(sheet, col, col, float64(wd)+4)
	}

	_, err := f.WriteTo(w)
	return err
}

func number(text string) (n int64, money bool, ok bool) {
	s := strings.TrimSpace(text)
	if strings.HasSuffix(s, "₽") {
		money = true
		s = strings.TrimSuffix(s, "₽")
	}
	s = strings.NewReplacer(" ", "", "\u00a0", "").Replace(s)
	n, err := strconv.ParseInt(s, 10, 64)
	return n, money, err == nil
}

func borders() []excelize.Border {
	var b []excelize.Border
	for _, side := range []string{"left", "right", "top", "bottom"} {
		b = append(b, excelize.Border{Type: side, Color: "BFBFBF", Style: 1})
	}
	return b
}
