package auth

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ivanmarfin/todo-app/backend/internal/contract"
)

var validLogin = regexp.MustCompile("^[a-zA-Z0-9_]{3,32}$")

func validate(c contract.Credentials) (string, contract.AuthErrorField) {
	if !validLogin.MatchString(c.Login) {
		return "", contract.Login
	}
	if c.Password == nil {
		return "", contract.Password
	}
	if n := utf8.RuneCountInString(*c.Password); n < 15 || n > 128 {
		return "", contract.Password
	}
	return strings.ToLower(c.Login), ""
}
