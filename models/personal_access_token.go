package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"slices"
	"time"

	"go.laravel.com/db"
)

// PersonalAccessToken is an API token a user created. The table keeps a
// SHA-256 hash of the token, so a leaked database doesn't leak working tokens.
type PersonalAccessToken struct {
	ID         int64             `json:"id"`
	UserID     int64             `json:"user_id"`
	Name       string            `json:"name"`
	Token      string            `json:"-"`
	Abilities  db.JSON[[]string] `json:"abilities"`
	LastUsedAt *time.Time        `json:"last_used_at"`
	ExpiresAt  *time.Time        `json:"expires_at"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// Can reports whether the token holds the ability.
func (t PersonalAccessToken) Can(ability string) bool {
	return slices.Contains(t.Abilities.V, "*") || slices.Contains(t.Abilities.V, ability)
}

// NewPlainTextToken returns a random token and the hash to store for it. The
// token ends with a CRC32 checksum, so secret scanners can recognize it.
func NewPlainTextToken() (plain, hashed string) {
	plain = randomString(40)
	plain += fmt.Sprintf("%08x", crc32.ChecksumIEEE([]byte(plain)))

	return plain, HashToken(plain)
}

// HashToken returns the SHA-256 hash that the table stores for a token.
func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}

type accessTokenKey struct{}

// WithAccessToken returns a copy of ctx whose request was authenticated with
// the token.
func WithAccessToken(ctx context.Context, token *PersonalAccessToken) context.Context {
	return context.WithValue(ctx, accessTokenKey{}, token)
}

// CurrentAccessToken returns the API token that authenticated the request,
// or nil when the request has none, such as a request with a session.
func CurrentAccessToken(ctx context.Context) *PersonalAccessToken {
	token, _ := ctx.Value(accessTokenKey{}).(*PersonalAccessToken)

	return token
}

// TokenCan reports whether the API token that authenticated the request
// holds the ability. Requests without a token, like those from the
// application's own pages, may do everything their user may.
func TokenCan(ctx context.Context, ability string) bool {
	token := CurrentAccessToken(ctx)

	return token == nil || token.Can(ability)
}

func randomString(length int) string {
	var out string
	for len(out) < length {
		out += rand.Text()
	}

	return out[:length]
}
