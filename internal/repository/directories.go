package repository

import (
	"autoservice/internal/models"
	"context"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) Masters() ([]models.Master, error) {
	c, cancel := ctx()
	defer cancel()
	rows, err := r.pool.Query(c, `SELECT id, name FROM masters ORDER BY name`)
	if err != nil {
		return nil, friendly(err)
	}
	res, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Master, error) {
		var m models.Master
		err := row.Scan(&m.ID, &m.Name)
		return m, err
	})
	return res, friendly(err)
}

func (r *Repo) CreateMaster(m models.Master) error {
	_, err := r.exec(`INSERT INTO masters (name) VALUES ($1)`, m.Name)
	return err
}

func (r *Repo) UpdateMaster(m models.Master) error {
	return mustAffect(r.exec(`UPDATE masters SET name = $2 WHERE id = $1`, m.ID, m.Name))
}

func (r *Repo) DeleteMaster(id int) error {
	return mustAffect(r.exec(`DELETE FROM masters WHERE id = $1`, id))
}

func (r *Repo) Cars() ([]models.Car, error) {
	c, cancel := ctx()
	defer cancel()
	rows, err := r.pool.Query(c, `SELECT id, num, color, mark, is_foreign FROM cars ORDER BY mark, num`)
	if err != nil {
		return nil, friendly(err)
	}
	res, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Car, error) {
		var c models.Car
		err := row.Scan(&c.ID, &c.Num, &c.Color, &c.Mark, &c.IsForeign)
		return c, err
	})

	return res, friendly(err)
}

func (r *Repo) CreateCar(c models.Car) error {
	_, err := r.exec(`INSERT INTO cars (num, color, mark, is_foreign) VALUES ($1,$2,$3,$4)`,
		c.Num, c.Color, c.Mark, c.IsForeign)
	return err
}

func (r *Repo) UpdateCar(x models.Car) error {
	return mustAffect(r.exec(
		`UPDATE cars SET num = $2, color = $3, mark = $4, is_foreign = $5 WHERE id = $1`,
		x.ID, x.Num, x.Color, x.Mark, x.IsForeign))
}

func (r *Repo) DeleteCar(id int) error {
	return mustAffect(r.exec(`DELETE FROM cars WHERE id = $1`, id))
}

func (r *Repo) Services() ([]models.Service, error) {
	c, cancel := ctx()
	defer cancel()

	rows, err := r.pool.Query(c,
		`SELECT id, name, cost_our, cost_foreign FROM services ORDER BY name`)
	if err != nil {
		return nil, friendly(err)
	}
	res, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.Service, error) {
		var s models.Service
		err := row.Scan(&s.ID, &s.Name, &s.CostOur, &s.CostForeign)
		return s, err
	})

	return res, friendly(err)
}

func (r *Repo) CreateService(s models.Service) error {
	_, err := r.exec(`INSERT INTO services (name, cost_our, cost_foreign) VALUES ($1, $2, $3)`,
		s.Name, s.CostOur, s.CostForeign)
	return err
}

func (r *Repo) UpdateService(s models.Service) error {
	return mustAffect(r.exec(
		`UPDATE services SET name = $2, cost_our = $3,cost_foreign = $4 WHERE id = $1`,
		s.ID, s.Name, s.CostOur, s.CostForeign))
}

func (r *Repo) ServiceWorksCount(id int) (int, error) {
	c, cancel := ctx()
	defer cancel()
	var n int
	err := r.pool.QueryRow(c, `SELECT count(*) FROM works WHERE service_id = $1`, id).Scan(&n)
	return n, friendly(err)
}

func (r *Repo) DeleteService(id int) error {
	// pgx.Tx — интерфейс из библиотеки pgx, описывающий открытую транзакцию. Это обёртка над одним соединением с БД, в котором уже выполнен BEGIN.
	return r.inTx(func(c context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(c, `DELETE FROM works WHERE service_id = $1`, id); err != nil {
			return err
		}
		tag, err := tx.Exec(c, `DELETE FROM services WHERE id = $1`, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}
