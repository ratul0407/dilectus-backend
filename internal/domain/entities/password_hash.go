package entities

import (
	"fmt"
	"strings"
)

type PasswordHash struct {
	value string
}

func NewPasswordHash(value string) (PasswordHash, error) {
	if len(value) != 60 || !strings.HasPrefix(value, "$2") {
		return PasswordHash{}, fmt.Errorf("%w: invalid password hash", ErrValidation)
	}
	return PasswordHash{
		value: value,
	}, nil
}

func (p PasswordHash) String() string {
	return p.value
}
