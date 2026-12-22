package auth

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestHashLimit(t *testing.T) {
	require.Equal(t, 2, cap(hashSlots))
	hashSlots <- struct{}{}
	hashSlots <- struct{}{}
	done := make(chan error, 1)
	go func() { _, err := hashPassword("another password"); done <- err }()
	select {
	case err := <-done:
		require.NoError(t, err)
		t.Fatal("limit exceeded")
	case <-time.After(150 * time.Millisecond):
	}
	<-hashSlots
	<-hashSlots
	require.NoError(t, <-done)
}

func TestPassword(t *testing.T) {
	const pass = " my long password "
	a, err := hashPassword(pass)
	require.NoError(t, err)
	b, err := hashPassword(pass)
	require.NoError(t, err)
	require.NotEqual(t, a, b)
	require.True(t, matches(pass, a))
	require.False(t, matches(pass[1:], a))
	require.False(t, matches(pass, "invalid"))
	require.Contains(t, a, "$argon2id$v=19$m=19456,t=2,p=1$")
}
