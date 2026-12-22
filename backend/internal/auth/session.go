package auth

import (
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const lifetime = 7 * 24 * time.Hour

type session struct {
	id               uuid.UUID
	raw              string
	created, expires time.Time
}

func issue(user uuid.UUID, key []byte, now time.Time) (session, error) {
	now = now.UTC().Truncate(time.Second)
	s := session{id: uuid.New(), created: now, expires: now.Add(lifetime)}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: user.String(), ID: s.id.String(), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(s.expires),
	})
	var err error
	s.raw, err = token.SignedString(key)
	return s, err
}

type identity struct{ user, token uuid.UUID }

func verify(r *http.Request, key []byte, now time.Time) (identity, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return identity{}, false
	}
	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(c.Value, &claims, func(*jwt.Token) (any, error) { return key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil || claims.IssuedAt == nil || claims.ExpiresAt.Sub(claims.IssuedAt.Time) != lifetime {
		return identity{}, false
	}
	uid, e1 := uuid.Parse(claims.Subject)
	tid, e2 := uuid.Parse(claims.ID)
	return identity{uid, tid}, e1 == nil && e2 == nil && uid != uuid.Nil && tid != uuid.Nil
}
