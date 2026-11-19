package ui

import (
	"autoservice/internal/export"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type reportData struct {
	Title   string
	Caption string
	Columns []Column
	Rows    [][]string
}

func (a *App) buildReportView(title string, params []fyne.CanvasObject,
	generate func() (reportData, error),
) fyne.CanvasObject {
	head := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	head.SizeName = theme.SizeNameSubHeadingText
	caption := widget.NewLabel("")
	caption.Wrapping = fyne.TextWrapWord

	result := container.NewStack()

	var last *reportData
	btnXLSX := widget.NewButtonWithIcon("В Excel", theme.DocumentSaveIcon(), func() {
		a.saveReport(last, ".xlsx", export.WriteXLSX)
	})
	btnTXT := widget.NewButtonWithIcon("В TXT", theme.DocumentSaveIcon(), func() {
		a.saveReport(last, ".txt", export.WriteTXT)
	})

	run := func() {
		rep, err := generate()
		if err != nil {
			a.showError(err)
			return
		}
		last = &rep
		caption.SetText(rep.Caption)
		grid := NewGrid(rep.Columns)
		grid.SetRows(rep.Rows)
		result.Objects = []fyne.CanvasObject{grid.Table}
		result.Refresh()
	}

	btnRun := widget.NewButtonWithIcon("Сформировать", theme.ViewRefreshIcon(), run)
	btnRun.Importance = widget.HighImportance

	tools := append(append([]fyne.CanvasObject{}, params...),
		btnRun, widget.NewSeparator(), btnXLSX, btnTXT)
	top := container.NewVBox(head, container.NewHBox(tools...), widget.NewSeparator(), caption)

	run()
	return container.NewBorder(top, nil, nil, nil, result)
}

func (a *App) saveReport(rep *reportData, ext string, write func(io.Writer, export.Table) error) {
	if rep == nil {
		a.showError(errors.New("сначала сформируйте отчёт"))
		return
	}
	table := export.Table{Title: rep.Title, Caption: rep.Caption, Rows: rep.Rows}
	for _, c := range rep.Columns {
		table.Headers = append(table.Headers, c.Title)
	}

	d := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil {
			a.showError(err)
			return
		}
		if wc == nil {
			return
		}
		werr := write(wc, table)
		cerr := wc.Close()
		if werr != nil {
			a.showError(werr)
			return
		}
		if cerr != nil {
			a.showError(cerr)
			return
		}
		dialog.ShowInformation("Отчёт сохранён", wc.URI().Path(), a.main)
	}, a.main)
	d.SetFileName(export.FileName(rep.Title, ext))
	d.SetFilter(storage.NewExtensionFileFilter([]string{ext}))
	d.Resize(fyne.NewSize(800, 550))
	d.Show()
}

func (a *App) costReportView() fyne.CanvasObject {
	from := widget.NewDateEntry()
	from.SetPlaceHolder("с даты")
	to := widget.NewDateEntry()
	to.SetPlaceHolder("по дату")

	generate := func() (reportData, error) {
		f, err := readOptionalDate("Период «с»", from)
		if err != nil {
			return reportData{}, err
		}
		t, err := readOptionalDate("Период «по»", to)
		if err != nil {
			return reportData{}, err
		}
		if f != nil && t != nil && f.After(*t) {
			return reportData{}, errors.New("дата «с» позже даты «по»")
		}

		tot, err := a.repo.PeriodTotals(f, t)
		if err != nil {
			return reportData{}, err
		}

		sum := tot.OurSum + tot.ForeignSum
		share := func(v int64) string {
			if sum == 0 {
				return "—"
			}
			return fmt.Sprintf("%.1f %%", float64(v)*100/float64(sum))
		}
		return reportData{
			Title:   "Стоимость обслуживания отечественных и импортных автомобилей",
			Caption: "Период: " + periodText(f, t),
			Columns: []Column{{"Категория", 240}, {"Работ", 100}, {"Сумма", 170}, {"Доля", 100}},
			Rows: [][]string{
				{"Отечественные", strconv.Itoa(tot.OurWorks), fmtMoney(tot.OurSum), share(tot.OurSum)},
				{"Иномарки", strconv.Itoa(tot.ForeignWorks), fmtMoney(tot.ForeignSum), share(tot.ForeignSum)},
				{"Итого", strconv.Itoa(tot.OurWorks + tot.ForeignWorks), fmtMoney(sum), share(sum)},
			},
		}, nil
	}

	params := []fyne.CanvasObject{
		widget.NewLabel("Период:"),
		container.NewGridWrap(fyne.NewSize(150, from.MinSize().Height), from),
		widget.NewLabel("—"),
		container.NewGridWrap(fyne.NewSize(150, to.MinSize().Height), to),
	}
	return a.buildReportView("Отчёт: стоимость обслуживания", params, generate)
}

func periodText(f, t *time.Time) string {
	switch {
	case f == nil && t == nil:
		return "за всё время"
	case f == nil:
		return "по " + fmtDate(*t)
	case t == nil:
		return "с " + fmtDate(*f)
	}
	return "с " + fmtDate(*f) + " по " + fmtDate(*t)
}

var monthNames = []string{
	"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь",
}

func (a *App) topMastersView() fyne.CanvasObject {
	now := time.Now()

	month := widget.NewSelect(monthNames, nil)
	month.SetSelectedIndex(int(now.Month()) - 1)

	var years []string
	for y := now.Year() - 3; y <= now.Year(); y++ {
		years = append(years, strconv.Itoa(y))
	}
	year := widget.NewSelect(years, nil)
	year.SetSelected(strconv.Itoa(now.Year()))

	generate := func() (reportData, error) {
		y, err := strconv.Atoi(year.Selected)
		if err != nil || month.SelectedIndex() < 0 {
			return reportData{}, errors.New("выберите месяц и год")
		}
		m := time.Month(month.SelectedIndex() + 1)
		first := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)

		top, err := a.repo.TopMasters(first)
		if err != nil {
			return reportData{}, err
		}

		period := month.Selected + " " + year.Selected
		caption := "Месяц: " + period +
			". Мастера отсортированы по числу разных обслуженных автомобилей."
		if len(top) == 0 {
			caption = "Месяц: " + period + ". В этом месяце работ не было."
		}
		rows := make([][]string, len(top))
		for i, t := range top {
			rows[i] = []string{strconv.Itoa(i + 1), t.Name, strconv.Itoa(t.Cars), strconv.Itoa(t.Works)}
		}
		return reportData{
			Title:   "Топ-5 мастеров за " + period,
			Caption: caption,
			Columns: []Column{{"Место", 80}, {"Мастер", 220}, {"Разных автомобилей", 190}, {"Всего работ", 140}},
			Rows:    rows,
		}, nil
	}

	params := []fyne.CanvasObject{
		widget.NewLabel("Месяц:"),
		container.NewGridWrap(fyne.NewSize(150, month.MinSize().Height), month),
		container.NewGridWrap(fyne.NewSize(100, year.MinSize().Height), year),
	}
	return a.buildReportView("Отчёт: топ-5 мастеров за месяц", params, generate)
}
