package auth

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/ivanmarfin/todo-app/backend/internal/contract"
)

const cookieName = "__Host-session"

func setCookie(w http.ResponseWriter, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func sendSession(w http.ResponseWriter, status int, user contract.User, raw string) {
	setCookie(w, raw, int(lifetime/time.Second))
	respond(w, status, user)
}
