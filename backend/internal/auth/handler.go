package auth

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/ivanmarfin/todo-app/backend/internal/contract"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

func credentials(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	var c contract.Credentials
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	if decoder.Decode(&c) != nil || !errors.Is(decoder.Decode(new(any)), io.EOF) {
		respond(w, 400, contract.AuthError{Message: "Некорректный запрос"})
		return "", "", false
	}
	login, field := validate(c)
	if field != "" {
		respond(w, 400, contract.AuthError{Message: "Проверьте поле", Field: &field})
		return "", "", false
	}
	return login, *c.Password, true
}

type store interface {
	register(context.Context, contract.User, string, session) error
	lookup(context.Context, string) (contract.User, string, error)
	save(context.Context, uuid.UUID, session) error
	active(context.Context, identity) (contract.User, error)
	revoke(context.Context, identity) error
}

type Handler struct {
	store
	key []byte
}

func New(db *sql.DB, key []byte) *Handler {
	return &Handler{store: repository{bun.NewDB(db, pgdialect.New())}, key: key}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request, _ contract.RegisterParams) {
	login, password, ok := credentials(w, r)
	if !ok {
		return
	}
	user := contract.User{Id: uuid.New(), Login: login}
	hash, hashErr := hashPassword(password)
	s, signErr := issue(user.Id, h.key, time.Now())
	err := errors.Join(hashErr, signErr)
	if err == nil {
		err = h.register(r.Context(), user, hash, s)
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_login_key" {
		respond(w, 409, contract.AuthError{Message: "Логин занят"})
		return
	}
	if err != nil {
		respond(w, 503, contract.AuthError{Message: "Сервис временно недоступен"})
		return
	}
	sendSession(w, 201, user, s.raw)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request, _ contract.LoginParams) {
	login, password, ok := credentials(w, r)
	if !ok {
		return
	}
	u, hash, err := h.lookup(r.Context(), login)
	missing := errors.Is(err, sql.ErrNoRows)
	if missing {
		// Сравнение с фиктивным PHC выполняет ту же работу для неизвестного логина.
		hash = "$argon2id$v=19$m=19456,t=2,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	}
	if err != nil && !missing {
		respond(w, 503, contract.AuthError{Message: "Сервис временно недоступен"})
		return
	}
	if !matches(password, hash) || missing {
		respond(w, 401, contract.AuthError{Message: "Неверный логин или пароль"})
		return
	}
	s, err := issue(u.Id, h.key, time.Now())
	if err != nil || h.save(r.Context(), u.Id, s) != nil {
		respond(w, 503, contract.AuthError{Message: "Сервис временно недоступен"})
		return
	}
	sendSession(w, 200, u, s.raw)
}

type userKey struct{}

func (h *Handler) protected(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, valid := verify(r, h.key, time.Now())
		if valid {
			u, err := h.active(r.Context(), id)
			if err == nil {
				next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
				return
			}
			if !errors.Is(err, sql.ErrNoRows) {
				respond(w, 503, contract.AuthError{Message: "Сервис временно недоступен"})
				return
			}
		}
		respond(w, 401, contract.AuthError{Message: "Сеанс не подтверждён"})
	}
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	h.protected(func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, r.Context().Value(userKey{}))
	})(w, r)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request, _ contract.LogoutParams) {
	if id, valid := verify(r, h.key, time.Now()); valid && h.revoke(r.Context(), id) != nil {
		respond(w, 503, contract.AuthError{Message: "Сервис временно недоступен"})
		return
	}
	setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}
