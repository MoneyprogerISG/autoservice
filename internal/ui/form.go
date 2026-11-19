package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type recordForm struct {
	Title          string
	Items          []*widget.FormItem
	IsNew          bool
	Add            func() error
	Update         func() error
	Delete         func() error
	DeleteQuestion func() string
	OnSaved        func()
}

func (a *App) showRecordForm(f recordForm) {
	w := a.fyne.NewWindow(f.Title)

	run := func(action func() error) {
		if err := action(); err != nil {
			dialog.ShowError(err, w)
			return
		}
		if f.OnSaved != nil {
			f.OnSaved()
		}
		w.Close()
	}

	btnAdd := widget.NewButtonWithIcon("Добавить", theme.ContentAddIcon(), func() { run(f.Add) })
	btnUpd := widget.NewButtonWithIcon("Изменить", theme.DocumentSaveIcon(), func() { run(f.Update) })
	btnDel := widget.NewButtonWithIcon("Удалить", theme.DeleteIcon(), func() {
		q := "Удалить эту запись?"
		if f.DeleteQuestion != nil {
			q = f.DeleteQuestion()
		}
		dialog.ShowConfirm("Удаление", q, func(ok bool) {
			if ok {
				run(f.Delete)
			}
		}, w)
	})
	btnClose := widget.NewButtonWithIcon("Закрыть", theme.CancelIcon(), w.Close)
	btnDel.Importance = widget.DangerImportance

	if f.IsNew {
		btnAdd.Importance = widget.HighImportance
		btnUpd.Disable()
		btnDel.Disable()
	} else {
		btnUpd.Importance = widget.HighImportance
	}

	bottom := container.NewVBox(widget.NewSeparator())
	if !a.isAdmin() {
		btnAdd.Disable()
		btnUpd.Disable()
		btnDel.Disable()
		for _, it := range f.Items {
			if d, ok := it.Widget.(fyne.Disableable); ok {
				d.Disable()
			}
		}
		hint := widget.NewLabel("Режим просмотра: изменять данные может только администратор")
		hint.Importance = widget.WarningImportance
		hint.Wrapping = fyne.TextWrapWord
		bottom.Add(hint)
	}
	bottom.Add(container.NewGridWithColumns(4, btnAdd, btnUpd, btnDel, btnClose))

	form := widget.NewForm(f.Items...)
	content := container.NewBorder(nil, container.NewPadded(bottom), nil, nil,
		container.NewPadded(form))
	w.SetContent(content)
	w.Resize(fyne.NewSize(560, max(content.MinSize().Height, 320)))
	w.CenterOnScreen()
	w.Show()
}
