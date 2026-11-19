package repository

import (
	"autoservice/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) Works(from, to *time.Time) ([]models.WorkView, error) {
	c, cancel := ctx()
	defer cancel()
	rows, err := r.pool.Query(c, `
		SELECT id, date_work, master_id, master_name, car_id, car_num, car_mark,
		       is_foreign, service_id, service_name, price
		  FROM v_works_full
		 WHERE ($1::date IS NULL OR date_work >= $1)
		   AND ($2::date IS NULL OR date_work <= $2)
		 ORDER BY date_work DESC, id DESC`, from, to)
	if err != nil {
		return nil, friendly(err)
	}
	res, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.WorkView, error) {
		var w models.WorkView
		err := row.Scan(&w.ID, &w.DateWork, &w.MasterID, &w.MasterName, &w.CarID,
			&w.CarNum, &w.CarMark, &w.IsForeign, &w.ServiceID, &w.ServiceName, &w.Price)
		return w, err
	})
	return res, friendly(err)
}

func (r *Repo) CreateWork(w models.Work) error {
	_, err := r.exec(
		`INSERT INTO works (date_work, master_id, car_id, service_id) VALUES ($1, $2, $3, $4)`,
		w.DateWork, w.MasterID, w.CarID, w.ServiceID)
	return err
}

func (r *Repo) UpdateWork(w models.Work) error {
	return mustAffect(r.exec(
		`UPDATE works SET date_work = $2, master_id = $3, car_id = $4, service_id = $5
		  WHERE id = $1`,
		w.ID, w.DateWork, w.MasterID, w.CarID, w.ServiceID))
}

func (r *Repo) DeleteWork(id int) error {
	return mustAffect(r.exec(`DELETE FROM works WHERE id = $1`, id))
}
