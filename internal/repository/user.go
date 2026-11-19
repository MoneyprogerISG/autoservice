package repository

import (
	"autoservice/internal/models"
	"errors"

	"github.com/jackc/pgx/v5"
)

type UserRecord struct {
	models.User
	PasswordHash string
}

var ErrUserNotFound = errors.New("пользователь не найден")

func (r *Repo) UserByLoginHash(loginHash string) (*UserRecord, error) {
	c, cancel := ctx()
	defer cancel()
	var u UserRecord
	err := r.pool.QueryRow(c,
		`SELECT id,password_hash,role,full_name FROM app_users WHERE login_hash = $1`,
		loginHash).Scan(&u.ID, &u.PasswordHash, &u.Role, &u.FullName)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, friendly(err)
	}
	return &u, nil
}
