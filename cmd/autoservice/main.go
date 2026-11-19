// Автоматизация работы автосервиса — клиентское приложение (курсовая работа).
package main

import (
	"autoservice/internal/config"
	"autoservice/internal/db"
	"autoservice/internal/repository"
	"autoservice/internal/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.NewWithID("ru.student.autoservice")

	cfg, _, err := config.Load("config.ini")
	if err != nil {
		fatal(a, "Ошибка настроек", err)
		return
	}
	pool, err := db.Connect(cfg.DB)
	if err != nil {
		fatal(a, "Нет подключения к БД",
			err, "Проверьте параметры в config.ini и что сервер PostgreSQL запущен.")
		return
	}
	defer pool.Close()

	ui.New(a, repository.New(pool)).ShowLogin()
	a.Run()
}

func fatal(a fyne.App, title string, err error, hints ...string) {
	w := a.NewWindow(title)
	msg := widget.NewLabel(err.Error())
	msg.Wrapping = fyne.TextWrapWord
	box := container.NewVBox(msg)
	for _, h := range hints {
		l := widget.NewLabel(h)
		l.Wrapping = fyne.TextWrapWord
		box.Add(l)
	}
	box.Add(widget.NewButton("Закрыть", a.Quit))
	content := container.NewPadded(box)
	w.SetContent(content)
	w.Resize(fyne.NewSize(520, content.MinSize().Height+20))
	w.CenterOnScreen()
	w.ShowAndRun()
}
