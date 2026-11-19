package ui

import (
	"autoservice/internal/models"
	"fmt"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func (a *App) mastersView() fyne.CanvasObject {
	var data []models.Master
	grid := NewGrid([]Column{{"Код", 70}, {"ФИО мастера", 320}})

	reload := func() {
		d, err := a.repo.Masters()
		if err != nil {
			a.showError(err)
			return
		}
		data = d
		rows := make([][]string, len(d))
		for i, m := range d {
			rows[i] = []string{strconv.Itoa(m.ID), m.Name}
		}
		grid.SetRows(rows)
	}
	open := func(m *models.Master) { a.masterForm(m, reload) }

	view := a.buildListView(listView{
		Title:    "Справочник «Мастера»",
		Grid:     grid,
		OnAdd:    func() { open(nil) },
		OnOpen:   func(i int) { m := data[i]; open(&m) },
		OnReload: reload,
	})
	reload()
	return view
}

func (a *App) masterForm(m *models.Master, onSaved func()) {
	name := widget.NewEntry()
	name.SetPlaceHolder("Фамилия И.О.")
	title := "Новый мастер"
	if m != nil {
		name.SetText(m.Name)
		title = "Мастер: " + m.Name
	}
	collect := func() (models.Master, error) {
		var x models.Master
		if m != nil {
			x.ID = m.ID
		}
		var err error
		x.Name, err = requireText("ФИО", name.Text, 20)
		return x, err
	}
	a.showRecordForm(recordForm{
		Title: title,
		IsNew: m == nil,
		Items: []*widget.FormItem{widget.NewFormItem("ФИО", name)},
		Add: func() error {
			x, err := collect()
			if err != nil {
				return err
			}
			return a.repo.CreateMaster(x)
		},
		Update: func() error {
			x, err := collect()
			if err != nil {
				return err
			}
			return a.repo.UpdateMaster(x)
		},
		Delete:  func() error { return a.repo.DeleteMaster(m.ID) },
		OnSaved: onSaved,
	})
}

func foreignText(f bool) string {
	if f {
		return "Иномарка"
	}
	return "Отечественный"
}

func (a *App) carsView() fyne.CanvasObject {
	var data []models.Car
	grid := NewGrid([]Column{
		{"Код", 70}, {"Гос. номер", 130}, {"Марка", 200}, {"Цвет", 140}, {"Тип", 150},
	})

	reload := func() {
		d, err := a.repo.Cars()
		if err != nil {
			a.showError(err)
			return
		}
		data = d
		rows := make([][]string, len(d))
		for i, c := range d {
			rows[i] = []string{strconv.Itoa(c.ID), c.Num, c.Mark, c.Color, foreignText(c.IsForeign)}
		}
		grid.SetRows(rows)
	}
	open := func(c *models.Car) { a.carForm(c, reload) }

	view := a.buildListView(listView{
		Title:    "Справочник «Автомобили»",
		Grid:     grid,
		OnAdd:    func() { open(nil) },
		OnOpen:   func(i int) { c := data[i]; open(&c) },
		OnReload: reload,
	})
	reload()
	return view
}

func (a *App) carForm(c *models.Car, onSaved func()) {
	num := widget.NewEntry()
	num.SetPlaceHolder("А123ВС77")
	mark := widget.NewEntry()
	mark.SetPlaceHolder("Lada Vesta")
	color := widget.NewEntry()
	color.SetPlaceHolder("Белый")
	foreign := widget.NewCheck("Иномарка", nil)

	title := "Новый автомобиль"
	if c != nil {
		num.SetText(c.Num)
		mark.SetText(c.Mark)
		color.SetText(c.Color)
		foreign.SetChecked(c.IsForeign)
		title = "Автомобиль " + c.Num
	}
	collect := func() (models.Car, error) {
		var x models.Car
		if c != nil {
			x.ID = c.ID
		}
		var err error
		if x.Num, err = requireText("Гос. номер", strings.ReplaceAll(num.Text, " ", ""), 10); err != nil {
			return x, err
		}
		if x.Mark, err = requireText("Марка", mark.Text, 20); err != nil {
			return x, err
		}
		if x.Color, err = requireText("Цвет", color.Text, 20); err != nil {
			return x, err
		}
		x.IsForeign = foreign.Checked
		return x, nil
	}
	a.showRecordForm(recordForm{
		Title: title,
		IsNew: c == nil,
		Items: []*widget.FormItem{
			widget.NewFormItem("Гос. номер", num),
			widget.NewFormItem("Марка", mark),
			widget.NewFormItem("Цвет", color),
			widget.NewFormItem("", foreign),
		},
		Add: func() error {
			x, err := collect()
			if err != nil {
				return err
			}
			return a.repo.CreateCar(x)
		},
		Update: func() error {
			x, err := collect()
			if err != nil {
				return err
			}
			return a.repo.UpdateCar(x)
		},
		Delete:  func() error { return a.repo.DeleteCar(c.ID) },
		OnSaved: onSaved,
	})
}

func (a *App) servicesView() fyne.CanvasObject {
	var data []models.Service
	grid := NewGrid([]Column{
		{"Код", 70},
		{"Наименование услуги", 260},
		{"Цена (отеч.)", 150},
		{"Цена (иномарка)", 160},
	})

	reload := func() {
		d, err := a.repo.Services()
		if err != nil {
			a.showError(err)
			return
		}
		data = d
		rows := make([][]string, len(d))
		for i, s := range d {
			rows[i] = []string{
				strconv.Itoa(s.ID), s.Name,
				fmtMoney(int64(s.CostOur)), fmtMoney(int64(s.CostForeign)),
			}
		}
		grid.SetRows(rows)
	}
	open := func(s *models.Service) { a.serviceForm(s, reload) }

	view := a.buildListView(listView{
		Title:    "Справочник «Услуги»",
		Grid:     grid,
		OnAdd:    func() { open(nil) },
		OnOpen:   func(i int) { s := data[i]; open(&s) },
		OnReload: reload,
	})
	reload()
	return view
}

func (a *App) serviceForm(s *models.Service, onSaved func()) {
	name := widget.NewEntry()
	name.SetPlaceHolder("Замена масла")
	costOur := widget.NewEntry()
	costOur.SetPlaceHolder("0")
	costForeign := widget.NewEntry()
	costForeign.SetPlaceHolder("0")

	title := "Новая услуга"
	if s != nil {
		name.SetText(s.Name)
		costOur.SetText(strconv.Itoa(s.CostOur))
		costForeign.SetText(strconv.Itoa(s.CostForeign))
		title = "Услуга: " + s.Name
	}
	collect := func() (models.Service, error) {
		var x models.Service
		if s != nil {
			x.ID = s.ID
		}
		var err error
		if x.Name, err = requireText("Наименование", name.Text, 20); err != nil {
			return x, err
		}
		if x.CostOur, err = parseCost("Цена для отечественных", costOur.Text); err != nil {
			return x, err
		}
		if x.CostForeign, err = parseCost("Цена для иномарок", costForeign.Text); err != nil {
			return x, err
		}
		return x, nil
	}
	a.showRecordForm(recordForm{
		Title: title,
		IsNew: s == nil,
		Items: []*widget.FormItem{
			widget.NewFormItem("Наименование", name),
			widget.NewFormItem("Цена для отечественных, ₽", costOur),
			widget.NewFormItem("Цена для иномарок, ₽", costForeign),
		},
		Add: func() error {
			x, err := collect()
			if err != nil {
				return err
			}
			return a.repo.CreateService(x)
		},
		Update: func() error {
			x, err := collect()
			if err != nil {
				return err
			}
			return a.repo.UpdateService(x)
		},
		Delete: func() error { return a.repo.DeleteService(s.ID) },
		DeleteQuestion: func() string {
			n, err := a.repo.ServiceWorksCount(s.ID)
			if err != nil || n == 0 {
				return fmt.Sprintf("Удалить услугу «%s»?", s.Name)
			}
			return fmt.Sprintf("По услуге «%s» в журнале %d работ(ы).\n"+
				"Они будут удалены вместе с услугой. Продолжить?", s.Name, n)
		},
		OnSaved: onSaved,
	})
}
