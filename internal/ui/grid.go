package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

type Column struct {
	Title string
	Width float32
}

type Grid struct {
	Table *widget.Table

	cols []Column
	rows [][]string
	sel  int

	OnSelect   func(row int)
	OnActivate func(row int)
	OnRowsSet  func(n int)
}

func NewGrid(cols []Column) *Grid {
	g := &Grid{cols: cols, sel: -1}

	t := widget.NewTableWithHeaders(
		func() (int, int) { return len(g.rows), len(g.cols) },
		func() fyne.CanvasObject { return newGridCell(g) },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			c := o.(*gridCell)
			c.row = id.Row
			text := ""
			if id.Row < len(g.rows) && id.Col < len(g.rows[id.Row]) {
				text = g.rows[id.Row][id.Col]
			}
			if id.Row == g.sel {
				c.Importance = widget.HighImportance
				c.TextStyle.Bold = true
			} else {
				c.Importance = widget.MediumImportance
				c.TextStyle.Bold = false
			}
			c.SetText(text)
		},
	)
	t.ShowHeaderColumn = false
	t.CreateHeader = func() fyne.CanvasObject {
		l := widget.NewLabel("")
		l.TextStyle.Bold = true
		l.Truncation = fyne.TextTruncateEllipsis
		return l
	}
	t.UpdateHeader = func(id widget.TableCellID, o fyne.CanvasObject) {
		if id.Col >= 0 && id.Col < len(g.cols) {
			o.(*widget.Label).SetText(g.cols[id.Col].Title)
		}
	}

	t.OnSelected = func(id widget.TableCellID) { g.selectRow(id.Row) }
	for i, c := range cols {
		t.SetColumnWidth(i, c.Width)
	}
	g.Table = t
	return g
}

func (g *Grid) SetRows(rows [][]string) {
	g.rows = rows
	g.sel = -1
	g.Table.UnselectAll()
	g.Table.Refresh()
	g.Table.ScrollToTop()
	if g.OnRowsSet != nil {
		g.OnRowsSet(len(rows))
	}
	if g.OnSelect != nil {
		g.OnSelect(-1)
	}
}

func (g *Grid) Selected() int { return g.sel }

func (g *Grid) selectRow(row int) {
	if row < 0 || row >= len(g.rows) || row == g.sel {
		return
	}
	g.sel = row
	g.Table.Refresh()
	if g.OnSelect != nil {
		g.OnSelect(row)
	}
}

type gridCell struct {
	widget.Label
	grid *Grid
	row  int
}

func newGridCell(g *Grid) *gridCell {
	c := &gridCell{grid: g}
	c.Truncation = fyne.TextTruncateEllipsis
	c.ExtendBaseWidget(c)
	return c
}

func (c *gridCell) Tapped(*fyne.PointEvent) { c.grid.selectRow(c.row) }

func (c *gridCell) DoubleTapped(*fyne.PointEvent) {
	c.grid.selectRow(c.row)
	if c.grid.OnActivate != nil && c.row >= 0 && c.row < len(c.grid.rows) {
		c.grid.OnActivate(c.row)
	}
}
