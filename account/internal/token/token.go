package token

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"time"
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

	hash := sha256.New().Sum([]byte(token.Plaintext))

	token.Hash = hash[:]

	return token, nil
}

func NewVerification(userID int64, ttl time.Duration) (*Token, error) {
	return New(userID, Verification, ttl, 16)
}

func (s *Store) CreateVerification(ctx context.Context, token *Token) error {
	query := `
		INSERT INTO tokens (user_id, token_hash, scope, expires_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT(user_id)
		WHERE scope = 'verification'
		DO UPDATE SET token_hash = EXCLUDED.token_hash, expires_at  = EXCLUDED.expires_at`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	args := []any{token.UserID, token.Hash, token.Scope, token.ExpiresAt}

	_, err := s.db.ExecContext(ctx, query, args...)

	return err
}
