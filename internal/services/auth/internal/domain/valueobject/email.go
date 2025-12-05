package valueobject

import (
	"regexp"
	"strings"

	autherror "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/error"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type Email struct {
	value string
}

func NewEmail(email string) (Email, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	if email == "" {
		return Email{}, autherror.ErrInvalidEmail
	}

	if !emailRegex.MatchString(email) {
		return Email{}, autherror.ErrInvalidEmail
	}

	return Email{value: email}, nil
}

func (e Email) String() string {
	return e.value
}

func (e Email) Value() string {
	return e.value
}
