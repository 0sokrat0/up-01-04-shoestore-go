// Package auth signs users in.
package auth

import (
	"context"
	"errors"
	"fmt"

	"shoestore/internal/entity"
)

type Users interface {
	FindByCredentials(ctx context.Context, login, password string) (*entity.User, error)
}

type UseCase struct {
	users Users
}

func New(users Users) *UseCase { return &UseCase{users: users} }

func (uc *UseCase) Login(ctx context.Context, login, password string) (*entity.User, error) {
	if login == "" || password == "" {
		return nil, entity.Inputf("Введите логин и пароль или нажмите «Войти как гость».")
	}
	user, err := uc.users.FindByCredentials(ctx, login, password)
	if errors.Is(err, entity.ErrNotFound) {
		return nil, entity.Inputf("Неверный логин или пароль. Проверьте раскладку клавиатуры и регистр букв и повторите ввод.")
	}
	if err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}
	return user, nil
}
