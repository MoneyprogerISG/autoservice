package ui

import (
	"autoservice/internal/auth"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const AppName = "Автосервис:учёт работ"

func (a *App) ShowLogin() {
	w := a.fyne.NewWindow("Автосервис — вход")

	login := widget.NewEntry()
	login.SetPlaceHolder("логин")
	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("пароль")
	errLabel := widget.NewLabel("")
	errLabel.Importance = widget.DangerImportance
	errLabel.Hide()

	var btn *widget.Button
	doLogin := func() {
		btn.Disable()
		defer btn.Enable()

		u, err := auth.Login(a.repo, login.Text, password.Text)
		if err != nil {
			errLabel.SetText(err.Error())
			errLabel.Show()
			password.SetText("")
			w.Canvas().Focus(password)
			return
		}
		a.user = u
		a.showMain()
		w.Close()
	}
	btn = widget.NewButtonWithIcon("Войти", theme.LoginIcon(), doLogin)
	btn.Importance = widget.HighImportance
	login.OnSubmitted = func(string) { w.Canvas().Focus(password) }
	password.OnSubmitted = func(string) { doLogin() }

	title := widget.NewLabelWithStyle(AppName,
		fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	form := widget.NewForm(
		widget.NewFormItem("Логин", login),
		widget.NewFormItem("Пароль", password),
	)
	content := container.NewPadded(container.NewVBox(
		title, widget.NewSeparator(), form, errLabel, btn))
	w.SetContent(content)
	w.Resize(fyne.NewSize(420, content.MinSize().Height+40))
	w.SetFixedSize(true)
	w.CenterOnScreen()
	w.Show()
	w.Canvas().Focus(login)
}
