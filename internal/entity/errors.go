package entity

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrArticleTaken = errors.New("article is taken")
	ErrForbidden    = errors.New("действие доступно только администратору")
)

type InputError struct {
	Msg string
}

func (e *InputError) Error() string { return e.Msg }

func Inputf(format string, args ...any) error {
	return &InputError{Msg: fmt.Sprintf(format, args...)}
}

func AsInputError(err error) (*InputError, bool) {
	var inputErr *InputError
	ok := errors.As(err, &inputErr)
	return inputErr, ok
}
