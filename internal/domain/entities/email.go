package entities

import (
	"fmt"
	"regexp"
)

type Email struct {
	value string
}

var emailRegex = regexp.MustCompile(
	`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`,
)

func NewEmail(value string) (Email, error) {
	if value == "" {
		return Email{}, fmt.Errorf("%w: value required", ErrValidation)
	}
	if !emailRegex.MatchString(value) {
		return Email{}, fmt.Errorf("%w: value required", ErrValidation)
	}
	return Email{value: value}, nil

}

func (e Email) Value() string {
	return e.value
}
