package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/ivanmarfin/todo-app/backend/internal/auth"

	"github.com/go-chi/chi/v5"
	"github.com/ivanmarfin/todo-app/backend/internal/contract"
)

type server struct{ *auth.Handler }

func NewRouter(origin string, db *sql.DB, key []byte) http.Handler {
	router := chi.NewRouter()
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/healthz" {
				w.Header().Set("Cache-Control", "no-store")
			}
			if r.Method == http.MethodPost && (len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != origin) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(contract.AuthError{Message: "Недопустимый источник"})
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	return contract.HandlerFromMux(server{auth.New(db, key)}, router)
}

func (server) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(contract.Health{Status: "ok"})
}
