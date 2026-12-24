package entities

import "fmt"

type Password struct {
	value string
}

func NewPassword(value string) (Password, error) {
	if len(value) < 8 {
		return Password{}, fmt.Errorf("%w: Password must be at least 8 characters long", ErrValidation)
	}
	if len(value) > 36 {
		return Password{}, fmt.Errorf("%w: Password must be less than 36 characters long", ErrValidation)
	}
	return Password{
		value: value,
	}, nil
}

func (p Password) String() string {
	return p.value
}
