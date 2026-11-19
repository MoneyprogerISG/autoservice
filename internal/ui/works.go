package ui

import (
	"autoservice/internal/models"
	"errors"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (a *App) worksView() fyne.CanvasObject {
	var data []models.WorkView
	grid := NewGrid([]Column{
		{"Дата", 110},
		{"Мастер", 150},
		{"Гос. номер", 120},
		{"Марка", 150},
		{"Тип", 140},
		{"Услуга", 200},
		{"Стоимость", 120},
	})

	from := widget.NewDateEntry()
	from.SetPlaceHolder("с даты")
	to := widget.NewDateEntry()
	to.SetPlaceHolder("по дату")
	footer := widget.NewLabel("")

	reload := func() {
		f, err := readOptionalDate("Период «с»", from)
		if err != nil {
			a.showError(err)
			return
		}
		t, err := readOptionalDate("Период «по»", to)
		if err != nil {
			a.showError(err)
			return
		}
		if f != nil && t != nil && f.After(*t) {
			a.showError(errors.New("дата «с» позже даты «по»"))
			return
		}
		d, err := a.repo.Works(f, t)
		if err != nil {
			a.showError(err)
			return
		}
		data = d
		var total int64
		rows := make([][]string, len(d))
		for i, w := range d {
			rows[i] = []string{
				fmtDate(w.DateWork), w.MasterName, w.CarNum, w.CarMark,
				foreignText(w.IsForeign), w.ServiceName, fmtMoney(int64(w.Price)),
			}
			total += int64(w.Price)
		}
		grid.SetRows(rows)
		footer.SetText(fmt.Sprintf("Работ: %d   ·   на сумму %s", len(d), fmtMoney(total)))
	}
	open := func(w *models.WorkView) { a.workForm(w, reload) }

	btnApply := widget.NewButtonWithIcon("Показать", theme.SearchIcon(), reload)
	btnReset := widget.NewButton("Сбросить", func() {
		from.SetDate(nil)
		to.SetDate(nil)
		reload()
	})
	period := container.NewHBox(
		widget.NewLabel("Период:"),
		container.NewGridWrap(fyne.NewSize(150, from.MinSize().Height), from),
		widget.NewLabel("—"),
		container.NewGridWrap(fyne.NewSize(150, to.MinSize().Height), to),
		btnApply, btnReset,
	)

	view := a.buildListView(listView{
		Title:    "Журнал работ",
		Grid:     grid,
		AddLabel: "Назначить работу",
		OnAdd:    func() { open(nil) },
		OnOpen:   func(i int) { w := data[i]; open(&w) },
		OnReload: reload,
		Extra:    []fyne.CanvasObject{period},
		Footer:   footer,
	})
	reload()
	return view
}

func readOptionalDate(field string, e *widget.DateEntry) (*time.Time, error) {
	if e.Text == "" {
		return nil, nil
	}
	if e.Date == nil || e.Validate() != nil {
		return nil, fmt.Errorf("%s: неверная дата «%s»", field, e.Text)
	}
	d := dateOnly(*e.Date)
	return &d, nil
}

func (a *App) workForm(w *models.WorkView, onSaved func()) {
	masters, err := a.repo.Masters()
	if err != nil {
		a.showError(err)
		return
	}
	cars, err := a.repo.Cars()
	if err != nil {
		a.showError(err)
		return
	}
	services, err := a.repo.Services()
	if err != nil {
		a.showError(err)
		return
	}

	masterIDs := map[string]int{}
	var masterOpts []string
	for _, m := range masters {
		masterOpts = append(masterOpts, m.Name)
		masterIDs[m.Name] = m.ID
	}
	carByLabel := map[string]models.Car{}
	var carOpts []string
	carLabel := func(c models.Car) string {
		return fmt.Sprintf("%s  ·  %s (%s)", c.Num, c.Mark, foreignText(c.IsForeign))
	}
	for _, c := range cars {
		l := carLabel(c)
		carOpts = append(carOpts, l)
		carByLabel[l] = c
	}
	serviceByLabel := map[string]models.Service{}
	var serviceOpts []string
	for _, s := range services {
		serviceOpts = append(serviceOpts, s.Name)
		serviceByLabel[s.Name] = s
	}

	date := widget.NewDateEntry()
	master := widget.NewSelect(masterOpts, nil)
	master.PlaceHolder = "выберите мастера"
	car := widget.NewSelect(carOpts, nil)
	car.PlaceHolder = "выберите автомобиль"
	service := widget.NewSelect(serviceOpts, nil)
	service.PlaceHolder = "выберите услугу"
	price := widget.NewLabel("—")
	price.TextStyle.Bold = true

	updatePrice := func() {
		c, okC := carByLabel[car.Selected]
		s, okS := serviceByLabel[service.Selected]
		if !okC || !okS {
			price.SetText("—")
			return
		}
		p := s.CostOur
		if c.IsForeign {
			p = s.CostForeign
		}
		price.SetText(fmtMoney(int64(p)))
	}
	car.OnChanged = func(string) { updatePrice() }
	service.OnChanged = func(string) { updatePrice() }

	title := "Назначение работы"
	if w != nil {
		d := w.DateWork
		date.SetDate(&d)
		master.SetSelected(w.MasterName)
		for _, c := range cars {
			if c.ID == w.CarID {
				car.SetSelected(carLabel(c))
			}
		}
		service.SetSelected(w.ServiceName)
		title = fmt.Sprintf("Работа от %s: %s", fmtDate(w.DateWork), w.ServiceName)
	} else {
		today := time.Now()
		date.SetDate(&today)
	}
	updatePrice()

	collect := func() (models.Work, error) {
		var x models.Work
		if w != nil {
			x.ID = w.ID
		}
		d, err := readOptionalDate("Дата", date)
		if err != nil {
			return x, err
		}
		if d == nil {
			return x, errors.New("укажите дату работы")
		}
		x.DateWork = *d
		var ok bool
		if x.MasterID, ok = masterIDs[master.Selected]; !ok {
			return x, errors.New("выберите мастера")
		}
		c, ok := carByLabel[car.Selected]
		if !ok {
			return x, errors.New("выберите автомобиль")
		}
		x.CarID = c.ID
		s, ok := serviceByLabel[service.Selected]
		if !ok {
			return x, errors.New("выберите услугу")
		}
		x.ServiceID = s.ID
		return x, nil
	}

	a.showRecordForm(recordForm{
		Title: title,
		IsNew: w == nil,
		Items: []*widget.FormItem{
			widget.NewFormItem("Дата", date),
			widget.NewFormItem("Мастер", master),
			widget.NewFormItem("Автомобиль", car),
			widget.NewFormItem("Услуга", service),
			widget.NewFormItem("Стоимость", price),
		},
		Add: func() error {
			x, err := collect()
			if err != nil {
				return err
			}
			return a.repo.CreateWork(x)
		},
		Update: func() error {
			x, err := collect()
			if err != nil {
				return err
			}
			return a.repo.UpdateWork(x)
		},
		Delete:  func() error { return a.repo.DeleteWork(w.ID) },
		OnSaved: onSaved,
	})
}
