package ui

import (
	"autoservice/internal/models"
	"autoservice/internal/repository"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
)

type App struct {
	fyne fyne.App
	repo *repository.Repo
	user *models.User
	main fyne.Window
}

func New(a fyne.App, repo *repository.Repo) *App {
	return &App{fyne: a, repo: repo}
}

func (a *App) isAdmin() bool { return a.user.IsAdmin() }

func (a *App) showError(err error) {
	if err != nil && a.main != nil {
		dialog.ShowError(err, a.main)
	}
}

const dateLayout = "02.01.2006"

func fmtDate(t time.Time) string { return t.Format(dateLayout) }

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func fmtMoney(v int64) string {
	s := strconv.FormatInt(v, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteRune('\u00a0')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String() + " ₽"
	}
	return b.String() + " ₽"
}

func requireText(field, value string, maxLen int) (string, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return "", fmt.Errorf("поле «%s» не заполнено", field)
	}
	if n := utf8.RuneCountInString(v); n > maxLen {
		return "", fmt.Errorf("поле «%s»: не больше %d символов (сейчас %d)", field, maxLen, n)
	}
	return v, nil
}

func parseCost(field, value string) (int, error) {
	v := strings.ReplaceAll(strings.TrimSpace(value), " ", "")
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("поле «%s»: введите целое число рублей", field)
	}
	if n < 0 {
		return 0, fmt.Errorf("поле «%s»: стоимость не может быть отрицательной", field)
	}
	return n, nil
}
