package valueobject

import (
	"unicode"

	autherror "gitlab.crja72.ru/16-go/poll-platform/internal/services/auth/internal/domain/error"
	"golang.org/x/crypto/bcrypt"
)

const (
	minPasswordLength = 8
	maxPasswordLength = 72
	bcryptCost        = 12
)

type Password struct {
	hash string
}

func NewPasswordFromPlain(plain string) (Password, error) {
	if err := validatePassword(plain); err != nil {
		return Password{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return Password{}, autherror.ErrPasswordHashingFailed
	}

	return Password{hash: string(hash)}, nil
}

func NewPasswordFromHash(hash string) Password {
	return Password{hash: hash}
}

func (p Password) Hash() string {
	return p.hash
}

func (p Password) Compare(plain string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(p.hash), []byte(plain))
	return err == nil
}

func validatePassword(password string) error {
	if len(password) < minPasswordLength {
		return autherror.ErrPasswordTooShort
	}

	if len(password) > maxPasswordLength {
		return autherror.ErrPasswordTooLong
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper || !hasLower || !hasNumber || !hasSpecial {
		return autherror.ErrPasswordTooWeak
	}

	return nil
}
