package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/ivanmarfin/todo-app/backend/internal/contract"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

type stubStore struct {
	user          contract.User
	hash          string
	err, writeErr error
}

func (s *stubStore) register(context.Context, contract.User, string, session) error { return s.err }
func (s *stubStore) lookup(context.Context, string) (contract.User, string, error) {
	return s.user, s.hash, s.err
}
func (s *stubStore) save(context.Context, uuid.UUID, session) error          { return s.writeErr }
func (s *stubStore) active(context.Context, identity) (contract.User, error) { return s.user, s.err }
func (s *stubStore) revoke(context.Context, identity) error                  { return s.err }

func TestAuthResponses(t *testing.T) {
	const body = `{"login":"Alex","password":" my long password "}`
	hash, err := hashPassword(" my long password ")
	require.NoError(t, err)
	down := errors.New("offline")
	duplicate := &pgconn.PgError{Code: "23505", ConstraintName: "users_login_key"}
	for _, tc := range []struct {
		name, path, body string
		err, writeErr    error
		status           int
	}{
		{"invalid", "register", "{", nil, nil, 400},
		{"missing", "login", "{}", nil, nil, 400},
		{"created", "register", body, nil, nil, 201},
		{"duplicate", "register", body, duplicate, nil, 409},
		{"rollback", "register", body, down, nil, 503},
		{"authenticated", "login", body, nil, nil, 200},
		{"unknown", "login", body, sql.ErrNoRows, nil, 401},
		{"wrong", "login", strings.Replace(body, " my", "my", 1), nil, nil, 401},
		{"lookup", "login", body, down, nil, 503},
		{"save", "login", body, nil, down, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &stubStore{user: contract.User{Id: uuid.New(), Login: "alex"}, hash: hash, err: tc.err, writeErr: tc.writeErr}
			h := Handler{store: store, key: make([]byte, 32)}
			r := httptest.NewRequest("POST", "/auth/"+tc.path, strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			if tc.path == "register" {
				h.Register(w, r, contract.RegisterParams{})
			} else {
				h.Login(w, r, contract.LoginParams{})
			}
			require.Equal(t, tc.status, w.Code)
			require.Equal(t, tc.status < 300, w.Header().Get("Set-Cookie") != "")
			require.NotContains(t, w.Body.String(), "password ")
			if tc.status == 401 {
				require.JSONEq(t, `{"message":"Неверный логин или пароль"}`, w.Body.String())
			}
		})
	}
}

func TestSessionStatus(t *testing.T) {
	store := &stubStore{user: contract.User{Id: uuid.New(), Login: "alex"}}
	h := Handler{store: store, key: make([]byte, 32)}
	s, err := issue(store.user.Id, h.key, time.Now())
	require.NoError(t, err)
	r := httptest.NewRequest("GET", "/auth/me", nil)
	w := httptest.NewRecorder()
	New(nil, h.key).Me(w, r)
	require.Equal(t, 401, w.Code)
	r.AddCookie(&http.Cookie{Name: cookieName, Value: s.raw, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	for _, tc := range []struct {
		err    error
		status int
	}{{nil, 200}, {sql.ErrNoRows, 401}, {errors.New("offline"), 503}} {
		store.err = tc.err
		w = httptest.NewRecorder()
		h.Me(w, r)
		require.Equal(t, tc.status, w.Code)
		require.Empty(t, w.Header().Get("Set-Cookie"))
	}
	w = httptest.NewRecorder()
	h.Logout(w, r, contract.LogoutParams{})
	require.Equal(t, 503, w.Code)
	require.Empty(t, w.Header().Get("Set-Cookie"))
	store.err = nil
	w = httptest.NewRecorder()
	h.Logout(w, r, contract.LogoutParams{})
	require.Equal(t, 204, w.Code)
	require.Contains(t, w.Header().Get("Set-Cookie"), "Max-Age=0")
}

func TestCleanupRetries(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	attempts := 0
	Cleanup(ctx, time.Millisecond, func(context.Context) error {
		attempts++
		if attempts == 1 {
			return errors.New("offline")
		}
		cancel()
		return nil
	})
	require.GreaterOrEqual(t, attempts, 2)
}
