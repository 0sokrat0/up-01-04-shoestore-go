package entity

import (
	"errors"
	"fmt"
)

// Errors returned by repositories.
var (
	// ErrNotFound means that the requested record does not exist.
	ErrNotFound = errors.New("not found")
	// ErrArticleTaken means that a product with the article already exists.
	ErrArticleTaken = errors.New("article is taken")
)

// InputError describes a mistake made by the user. Its text is meant to be
// shown as is, so it says what is wrong and how to fix it.
type InputError struct {
	Msg string
}

func (e *InputError) Error() string { return e.Msg }

// Inputf creates an InputError with a formatted message.
func Inputf(format string, args ...any) error {
	return &InputError{Msg: fmt.Sprintf(format, args...)}
}

// AsInputError reports whether err is an InputError and returns it.
func AsInputError(err error) (*InputError, bool) {
	var inputErr *InputError
	ok := errors.As(err, &inputErr)
	return inputErr, ok
}
