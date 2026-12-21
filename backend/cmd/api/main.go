package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/ivanmarfin/todo-app/backend/internal/httpapi"
)

func main() {
	srv := &http.Server{Addr: ":8080", Handler: httpapi.NewRouter(), ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("HTTP server stopped", "error", err)
		os.Exit(1)
	}
}
