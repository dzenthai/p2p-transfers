package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"strconv"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

type Token struct {
	UserID    int64
	Plaintext string
	Hash      []byte
	Scope
	ExpiresAt time.Time
}

type Scope string

const (
	Verification Scope = "verification"
	Refresh      Scope = "refresh"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func New(userID int64, scope Scope, ttl time.Duration, len int) (*Token, error) {
	token := &Token{
		UserID:    userID,
		Scope:     scope,
		ExpiresAt: time.Now().Add(ttl),
	}

	randBytes := make([]byte, len)

	_, err := rand.Read(randBytes)
	if err != nil {
		return nil, err
	}

	token.Plaintext = base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(randBytes)

	hash := sha256.Sum256([]byte(token.Plaintext))

	token.Hash = hash[:]

	return token, nil
}

func NewVerification(userID int64, ttl time.Duration) (*Token, error) {
	return New(userID, Verification, ttl, 16)
}

func NewRefresh(userID int64, ttl time.Duration) (*Token, error) {
	return New(userID, Refresh, ttl, 32)
}

func (s *Store) CreateVerification(ctx context.Context, token *Token) error {
	query := `
		INSERT INTO tokens (user_id, token_hash, scope, expires_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT(user_id)
		WHERE scope = 'verification'
		DO UPDATE SET token_hash = EXCLUDED.token_hash, expires_at  = EXCLUDED.expires_at`

	return s.create(ctx, query, token)
}

func (s *Store) CreateRefresh(ctx context.Context, token *Token) error {
	query := `INSERT INTO tokens (user_id, token_hash, scope, expires_at) VALUES ($1, $2, $3, $4)`

	return s.create(ctx, query, token)
}

func (s *Store) create(ctx context.Context, query string, token *Token) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	args := []any{token.UserID, token.Hash, token.Scope, token.ExpiresAt}

	_, err := s.db.ExecContext(ctx, query, args...)

	return err
}

func (s *Store) DeleteTokenByUserID(ctx context.Context, userID int64, scope Scope) error {
	query := `DELETE FROM tokens WHERE user_id = $1 AND scope = $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, userID, scope)

	return err
}

func GenerateJWT(userID int64, expiresAt time.Duration, secretKey string) (string, error) {
	claims := jwt.RegisteredClaims{
		Issuer:    "auth",
		Subject:   strconv.FormatInt(userID, 10),
		ExpiresAt: &jwt.NumericDate{Time: time.Now().Add(expiresAt)},
		IssuedAt:  &jwt.NumericDate{Time: time.Now()},
		ID:        uuid.New().String(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(secretKey))
}
