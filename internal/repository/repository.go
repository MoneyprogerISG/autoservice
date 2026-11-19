package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

func ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 15*time.Second)
}

func (r *Repo) inTx(fn func(c context.Context, tx pgx.Tx) error) error {
	c, cancel := ctx()
	defer cancel()

	tx, err := r.pool.Begin(c)
	if err != nil {
		return friendly(err)
	}

	defer tx.Rollback(c)

	if err := fn(c, tx); err != nil {
		return friendly(err)
	}
	return friendly(tx.Commit(c))
}

func (r *Repo) exec(sql string, args ...any) (int64, error) {
	c, cancel := ctx()
	defer cancel()
	tag, err := r.pool.Exec(c, sql, args...)
	if err != nil {
		return 0, friendly(err)
	}
	return tag.RowsAffected(), nil
}

var ErrNotFound = errors.New("запись не найдена - возможно, её уже удалили. Обновите таблицу")

func mustAffect(n int64, err error) error {
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

var constraintMessages = map[string]string{
	"cars_num_key":                "Автомобиль с таким номером уже существует",
	"chk_cars_num_format":         "Номер должен быть в формате А123ВС77 или А123ВС177 (буквы А В Е К М Н О Р С Т У Х)",
	"chk_cars_text_not_empty":     "Цвет и марка не могут быть пустыми",
	"masters_name_unique":         "Мастер с таким именем уже есть",
	"chk_masters_name_not_empty":  "Имя мастера не может быть пустым",
	"uq_services_name":            "Услуга с таким названием уже есть",
	"chk_services_name_not_empty": "Название услуги не может быть пустым",
	"chk_cost_our":                "Стоимость не может быть отрицательной",
	"chk_cost_foreign":            "Стоимость не может быть отрицательной",
	"fk_works_cars":               "Выбранный автомобиль не найден",
	"fk_works_masters":            "Выбранный мастер не найден",
	"fk_works_services":           "Выбранная услуга не найдена",
}

func friendly(err error) error {
	if err == nil {
		return nil
	}
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		if errors.Is(err, context.DeadlineExceeded) {
			return errors.New("БД не ответила вовремя. Проверьте, запущен ли сервер PostgreSQL")
		}
		return err
	}

	if msg, ok := constraintMessages[pg.ConstraintName]; ok {
		return errors.New(msg)
	}
	switch pg.Code {
	case "P0001":
		return errors.New(strings.Join(strings.Fields(pg.Message), " "))
	case "22001":
		return errors.New("Слишком длинное значение одного из полей")
	case "23505":
		return errors.New("Такая запись уже существует")
	case "23514":
		return errors.New("Значение не прошло проверку: " + pg.Message)
	case "23503":
		return errors.New("Есть связанные записи — операция невозможна")
	case "42501":
		return errors.New("Недостаточно прав в БД для этой операции")
	}

	return errors.New("Ошибка БД: " + pg.Message)
}
