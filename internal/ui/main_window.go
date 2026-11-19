package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func (a *App) showMain() {
	role := "только просмотр"
	if a.isAdmin() {
		role = "полный доступ"
	}
	w := a.fyne.NewWindow(AppName + " — " + a.user.FullName)
	a.main = w

	w.SetOnClosed(func() {
		if a.main == w {
			a.fyne.Quit()
		}
	})

	content := container.NewStack()
	setView := func(v fyne.CanvasObject) {
		content.Objects = []fyne.CanvasObject{container.NewPadded(v)}
		content.Refresh()
	}

	quit := fyne.NewMenuItem("Выход", nil) // Fyne сам закроет все окна
	quit.IsQuit = true

	w.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu("Файл",
			fyne.NewMenuItem("Сменить пользователя", a.logout),
			fyne.NewMenuItemSeparator(),
			quit,
		),
		fyne.NewMenu("Справочники",
			fyne.NewMenuItem("Мастера", func() { setView(a.mastersView()) }),
			fyne.NewMenuItem("Автомобили", func() { setView(a.carsView()) }),
			fyne.NewMenuItem("Услуги", func() { setView(a.servicesView()) }),
		),
		fyne.NewMenu("Журналы",
			fyne.NewMenuItem("Журнал работ", func() { setView(a.worksView()) }),
		),
		fyne.NewMenu("Отчёты",
			fyne.NewMenuItem("Стоимость обслуживания отечественных и импортных авто",
				func() { setView(a.costReportView()) }),
			fyne.NewMenuItem("Топ-5 мастеров за месяц", func() { setView(a.topMastersView()) }),
		),
	))

	status := widget.NewLabel(fmt.Sprintf("Пользователь: %s (%s)   ·   права: %s",
		a.user.FullName, a.user.Login, role))
	status.Importance = widget.LowImportance

	w.SetContent(container.NewBorder(nil,
		container.NewVBox(widget.NewSeparator(), status), nil, nil, content))
	setView(a.worksView())
	w.Resize(fyne.NewSize(1150, 680))
	w.CenterOnScreen()
	w.Show()
}

func (a *App) logout() {
	old := a.main
	a.user = nil
	a.main = nil
	a.ShowLogin()
	if old != nil {
		old.Close()
	}
}
