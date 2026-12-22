package auth

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/ivanmarfin/todo-app/backend/internal/contract"
	"github.com/stretchr/testify/require"
)

func TestSessionResponse(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	defer slog.SetDefault(old)
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	user := contract.User{Id: uuid.New(), Login: "alex"}
	w := httptest.NewRecorder()
	sendSession(w, 201, user, "private.jwt.value")
	res := w.Result()
	defer func() { require.NoError(t, res.Body.Close()) }()
	require.Equal(t, 201, res.StatusCode)
	require.Equal(t, "no-store", res.Header.Get("Cache-Control"))
	require.Len(t, res.Cookies(), 1)
	c := res.Cookies()[0]
	require.Equal(t, "__Host-session", c.Name)
	require.Equal(t, "private.jwt.value", c.Value)
	require.True(t, c.HttpOnly && c.Secure && c.Domain == "" && c.Path == "/" && c.SameSite == http.SameSiteLaxMode && c.MaxAge == 604800)
	body, err := json.Marshal(user)
	require.NoError(t, err)
	require.JSONEq(t, string(body), w.Body.String())
	require.Empty(t, logs.String())
}
