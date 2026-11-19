package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type listView struct {
	Title    string
	Grid     *Grid
	AddLabel string
	OnAdd    func()
	OnOpen   func(row int)
	OnReload func()
	Extra    []fyne.CanvasObject
	Footer   *widget.Label
}

func (a *App) buildListView(v listView) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(v.Title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.SizeName = theme.SizeNameSubHeadingText

	addLabel := v.AddLabel
	if addLabel == "" {
		addLabel = "Добавить"
	}
	btnAdd := widget.NewButtonWithIcon(addLabel, theme.ContentAddIcon(), v.OnAdd)
	btnAdd.Importance = widget.HighImportance
	btnOpen := widget.NewButtonWithIcon("Открыть", theme.DocumentIcon(), func() {
		if i := v.Grid.Selected(); i >= 0 {
			v.OnOpen(i)
		}
	})
	btnOpen.Disable()
	btnReload := widget.NewButtonWithIcon("Обновить", theme.ViewRefreshIcon(), v.OnReload)

	tools := []fyne.CanvasObject{}
	if a.isAdmin() {
		tools = append(tools, btnAdd)
	}
	tools = append(tools, btnOpen, btnReload)
	if len(v.Extra) > 0 {
		tools = append(tools, widget.NewSeparator())
		tools = append(tools, v.Extra...)
	}

	count := v.Footer
	if count == nil {
		count = widget.NewLabel("")
	}
	hint := widget.NewLabel("Двойной щелчок по строке открывает карточку записи")
	hint.Importance = widget.LowImportance

	v.Grid.OnSelect = func(row int) {
		if row >= 0 {
			btnOpen.Enable()
		} else {
			btnOpen.Disable()
		}
	}
	v.Grid.OnActivate = v.OnOpen
	if v.Footer == nil {
		v.Grid.OnRowsSet = func(n int) { count.SetText(fmt.Sprintf("Записей: %d", n)) }
	}

	top := container.NewVBox(title, container.NewHBox(tools...), widget.NewSeparator())
	bottom := container.NewBorder(nil, nil, count, hint)
	return container.NewBorder(top, bottom, nil, nil, v.Grid.Table)
}
