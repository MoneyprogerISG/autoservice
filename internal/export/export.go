package export

import (
	"strings"
	"time"
)

type Table struct {
	Title   string
	Caption string
	Headers []string
	Rows    [][]string
}

func generated() string {
	return "Сформирован: " + time.Now().Format("02.01.2006 15:04")
}

func FileName(title, ext string) string {
	clean := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) {
			return '_'
		}
		return r
	}, title)
	return clean + " " + time.Now().Format("2006-01-02") + ext
}
