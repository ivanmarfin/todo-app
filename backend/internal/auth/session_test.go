package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/ivanmarfin/todo-app/backend/internal/contract"
	"github.com/stretchr/testify/require"
)

func TestIssue(t *testing.T) {
	user := contract.User{Id: uuid.New(), Login: "alex"}
	key := make([]byte, 32)
	now := time.Now().UTC().Truncate(time.Second)
	session, err := issue(user.Id, key, now)
	require.NoError(t, err)
	parsed, err := jwt.Parse(session.raw, func(*jwt.Token) (any, error) { return key, nil }, jwt.WithValidMethods([]string{"HS256"}))
	require.NoError(t, err)
	require.Equal(t, jwt.MapClaims{"sub": user.Id.String(), "jti": session.id.String(), "iat": float64(now.Unix()), "exp": float64(now.Unix() + 604800)}, parsed.Claims)
}

func TestVerify(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	key := make([]byte, 32)
	user := uuid.New()
	s, err := issue(user, key, now)
	require.NoError(t, err)
	req := httptest.NewRequest("GET", "/auth/me", nil)
	_, ok := verify(req, key, now)
	require.False(t, ok)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: s.raw, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	id, ok := verify(req, key, s.expires.Add(-time.Second))
	require.True(t, ok)
	require.Equal(t, identity{user, s.id}, id)
	_, ok = verify(req, key, s.expires)
	require.False(t, ok)
	_, ok = verify(req, []byte("wrong"), now)
	require.False(t, ok)
	_, ok = verify(req, key, now.Add(-time.Second))
	require.False(t, ok)
	for _, field := range []string{"sub", "jti", "iat", "exp"} {
		claims := jwt.MapClaims{"sub": user.String(), "jti": s.id.String(), "iat": now.Unix(), "exp": s.expires.Unix()}
		delete(claims, field)
		raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(key)
		require.NoError(t, err)
		req.Header.Del("Cookie")
		req.AddCookie(&http.Cookie{Name: cookieName, Value: raw, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		_, ok = verify(req, key, now)
		require.False(t, ok, field)
	}
}
