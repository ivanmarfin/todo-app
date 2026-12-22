package auth

import (
	"strings"
	"testing"

	"github.com/ivanmarfin/todo-app/backend/internal/contract"
	"github.com/stretchr/testify/require"
)

func TestCredentials(t *testing.T) {
	pass := " " + strings.Repeat("😺", 13) + " "
	c := contract.Credentials{Login: "A_1", Password: &pass}
	login, field := validate(c)
	require.Equal(t, "a_1", login)
	require.Empty(t, field)
	require.Equal(t, pass, *c.Password)
	long := strings.Repeat("🐈", 128)
	_, field = validate(contract.Credentials{Login: strings.Repeat("Z", 32), Password: &long})
	require.Empty(t, field)
	for _, n := range []int{14, 129} {
		p := strings.Repeat("😺", n)
		_, field = validate(contract.Credentials{Login: "abc", Password: &p})
		require.Equal(t, contract.Password, field)
	}
	_, field = validate(contract.Credentials{Login: "abc"})
	require.Equal(t, contract.Password, field)
	for _, s := range []string{"", "ab", strings.Repeat("a", 33), "abc ", "абв", "a-b", "aKb"} {
		_, field = validate(contract.Credentials{Login: s, Password: &pass})
		require.Equal(t, contract.Login, field)
	}
}
