package auth

import (
	"autoservice/internal/models"
	"autoservice/internal/repository"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var ErrBadCredentials = errors.New("неверный логин или пароль")

func HashLogin(login string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(login))))
	return hex.EncodeToString(sum[:])
}

func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

func Login(repo *repository.Repo, login, password string) (*models.User, error) {
	if strings.TrimSpace(login) == "" || password == "" {
		return nil, errors.New("введите логин и пароль")
	}
	rec, err := repo.UserByLoginHash(HashLogin(login))
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, ErrBadCredentials
	}
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(rec.PasswordHash), []byte(password)) != nil {
		return nil, ErrBadCredentials
	}
	u := rec.User
	u.Login = strings.TrimSpace(login)
	return &u, nil
}
