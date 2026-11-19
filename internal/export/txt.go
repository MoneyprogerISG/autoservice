package export

import (
	"bufio"
	"io"
	"strings"
	"unicode/utf8"
)

func WriteTXT(w io.Writer, t Table) error {
	widths := make([]int, len(t.Headers))
	for i, h := range t.Headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, row := range t.Rows {
		for i, cell := range row {
			if i < len(widths) {
				widths[i] = max(widths[i], utf8.RuneCountInString(cell))
			}
		}
	}

	line := func(cells []string) string {
		parts := make([]string, len(widths))
		for i := range widths {
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			parts[i] = cell + strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell))
		}
		return strings.TrimRight(strings.Join(parts, " | "), " ")
	}
	total := 0
	for _, wd := range widths {
		total += wd
	}
	sep := strings.Repeat("-", total+3*(len(widths)-1))

	b := bufio.NewWriter(w)
	b.WriteString(t.Title + "\r\n")
	if t.Caption != "" {
		b.WriteString(t.Caption + "\r\n")
	}
	b.WriteString(generated() + "\r\n\r\n")
	b.WriteString(line(t.Headers) + "\r\n")
	b.WriteString(sep + "\r\n")
	for _, row := range t.Rows {
		b.WriteString(line(row) + "\r\n")
	}
	if len(t.Rows) == 0 {
		b.WriteString("(нет данных)\r\n")
	}
	return b.Flush()
}
