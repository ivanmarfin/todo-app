package auth

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"github.com/ivanmarfin/todo-app/backend/internal/contract"
	"github.com/uptrace/bun"
)

type repository struct{ db *bun.DB }

func (h repository) register(ctx context.Context, u contract.User, hash string, s session) error {
	return h.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO users (id,login,password_hash) VALUES (?,?,?)", u.Id, u.Login, hash)
		if err != nil {
			return err
		}
		return saveSession(ctx, tx, u.Id, s)
	})
}

func saveSession(ctx context.Context, db bun.IDB, id uuid.UUID, s session) error {
	_, err := db.ExecContext(ctx, "INSERT INTO tokens (id,user_id,created_at,expires_at) VALUES (?,?,?,?)", s.id, id, s.created, s.expires)
	return err
}

func (h repository) lookup(ctx context.Context, login string) (contract.User, string, error) {
	u := contract.User{Login: login}
	var hash string
	err := h.db.QueryRowContext(ctx, "SELECT id,password_hash FROM users WHERE login=?", login).Scan(&u.Id, &hash)
	return u, hash, err
}

func (h repository) active(ctx context.Context, id identity) (contract.User, error) {
	u := contract.User{Id: id.user}
	err := h.db.QueryRowContext(ctx, `SELECT login FROM users JOIN tokens ON users.id=tokens.user_id
 WHERE tokens.id=? AND users.id=? AND tokens.expires_at>now()`, id.token, id.user).Scan(&u.Login)
	return u, err
}

func (h repository) revoke(ctx context.Context, id identity) error {
	_, err := h.db.ExecContext(ctx, "DELETE FROM tokens WHERE id=? AND user_id=?", id.token, id.user)
	return err
}

func (h repository) save(ctx context.Context, id uuid.UUID, s session) error {
	return saveSession(ctx, h.db, id, s)
}

func ExpiredSessions(db *sql.DB) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := db.ExecContext(ctx, "DELETE FROM tokens WHERE expires_at<=now()")
		return err
	}
}
