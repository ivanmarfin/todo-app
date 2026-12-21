package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ivanmarfin/todo-app/backend/internal/contract"
)

type server struct{}

func NewRouter() http.Handler {
	return contract.HandlerFromMux(server{}, chi.NewRouter())
}

func (server) Health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(contract.Health{Status: "ok"})
}
