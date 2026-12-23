package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Token lifetimes. There is no server-side revocation: a token works until it
// expires or JWT_SECRET changes.
const (
	AccessLife  = 15 * time.Minute
	RefreshLife = 30 * 24 * time.Hour
)

// Kind stops one token type being used as the other.
type Kind string

const (
	Access  Kind = "access"
	Refresh Kind = "refresh"
)

type claims struct {
	Kind Kind `json:"typ"`
	jwt.RegisteredClaims
}

// Tokens signs and reads HS256 JWTs.
type Tokens struct {
	Secret []byte
	Now    func() time.Time
}

// Issue returns a token of the given kind for a member.
func (t Tokens) Issue(kind Kind, memberID int64) (string, error) {
	life := AccessLife
	if kind == Refresh {
		life = RefreshLife
	}
	now := t.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		Kind: kind,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(memberID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(life)),
		},
	}).SignedString(t.Secret)
}

// MemberID checks a token of the given kind and returns whose it is.
func (t Tokens) MemberID(kind Kind, token string) (int64, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c,
		func(*jwt.Token) (any, error) { return t.Secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(t.Now))
	if err != nil {
		return 0, err
	}
	if c.Kind != kind {
		return 0, errors.New("wrong token type")
	}
	return strconv.ParseInt(c.Subject, 10, 64)
}
