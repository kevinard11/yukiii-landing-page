package business

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

var ErrWeakPassword = errors.New("password tidak memenuhi syarat keamanan")
var ErrPasswordTooLong = errors.New("password melewati batas bcrypt 72 byte")

// ValidatePassword Memeriksa panjang password serta syarat huruf besar, kecil, angka, dan simbol.
func ValidatePassword(password string) error {
	if len(password) > 72 {
		return ErrPasswordTooLong
	}
	if utf8.RuneCountInString(password) < 8 {
		return ErrWeakPassword
	}

	var hasLower, hasUpper, hasNumber, hasSymbol bool
	for _, character := range password {
		switch {
		case unicode.IsLower(character):
			hasLower = true
		case unicode.IsUpper(character):
			hasUpper = true
		case unicode.IsDigit(character):
			hasNumber = true
		case unicode.IsPunct(character), unicode.IsSymbol(character):
			hasSymbol = true
		}
	}
	if !hasLower || !hasUpper || !hasNumber || !hasSymbol {
		return ErrWeakPassword
	}
	return nil
}
