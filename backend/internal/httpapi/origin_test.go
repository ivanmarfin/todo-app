package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOrigin(t *testing.T) {
	for _, path := range []string{"/auth/register", "/auth/login", "/auth/logout"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		w := httptest.NewRecorder()
		NewRouter("http://localhost:5173", nil, nil).ServeHTTP(w, req)
		require.Equal(t, 403, w.Code)
		req.Header.Set("Origin", "https://example.org")
		w = httptest.NewRecorder()
		NewRouter("http://localhost:5173", nil, nil).ServeHTTP(w, req)
		require.Equal(t, 403, w.Code)
		req.Header.Set("Origin", "http://localhost:5173")
		w = httptest.NewRecorder()
		NewRouter("http://localhost:5173", nil, nil).ServeHTTP(w, req)
		require.NotEqual(t, 403, w.Code)
	}
}
