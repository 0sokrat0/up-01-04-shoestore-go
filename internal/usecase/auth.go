package usecase

import (
	"context"
	"errors"
	"fmt"

	"shoestore/internal/entity"
)

// AuthUseCase signs users in.
type AuthUseCase struct {
	users UserRepo
}

// NewAuth creates the sign-in use case.
func NewAuth(users UserRepo) *AuthUseCase { return &AuthUseCase{users: users} }

// Login finds the user with the given login and password.
func (uc *AuthUseCase) Login(ctx context.Context, login, password string) (*entity.User, error) {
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
