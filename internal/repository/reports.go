package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type PeriodTotals struct {
	OurSum       int64
	ForeignSum   int64
	OurWorks     int
	ForeignWorks int
}

func (r *Repo) PeriodTotals(from, to *time.Time) (PeriodTotals, error) {
	c, cancel := ctx()
	defer cancel()
	var t PeriodTotals
	err := r.pool.QueryRow(c,
		`CALL p_period_totals ($1, $2, NULL, NULL, NULL, NULL)`, from, to).
		Scan(&t.OurSum, &t.ForeignSum, &t.OurWorks, &t.ForeignWorks)
	return t, friendly(err)
}

type TopMasters struct {
	ID    int
	Name  string
	Cars  int
	Works int
}

func (r *Repo) TopMasters(month time.Time) ([]TopMasters, error) {
	var res []TopMasters
	err := r.inTx(func(c context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(c, `CALL p_top_masters($1, 'top_masters')`, month); err != nil {
			return err
		}
		rows, err := tx.Query(c, `FETCH ALL FROM top_masters`)
		if err != nil {
			return err
		}
		res, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (TopMasters, error) {
			var m TopMasters
			return m, row.Scan(&m.ID, &m.Name, &m.Cars, &m.Works)
		})
		return err
	})
	return res, err
}
