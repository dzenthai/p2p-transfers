package token

import (
	"account/internal/validator"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base32"
	"errors"
	"strconv"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
)

var ErrNothingToDelete = errors.New("nothing to delete")

type Token struct {
	UserID    int64
	Plaintext string
	Hash      []byte
	Scope
	ExpiresAt time.Time
}

type Scope string

const (
	Verification           Scope = "verification"
	Refresh                Scope = "refresh"
	verificationTokenBytes       = 16
	refreshTokenBytes            = 32
)

var tokenEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

func ValidateRefreshToken(v *validator.Validator, plaintext string) {
	v.Check(plaintext != "", "token", "must be provided")
	v.Check(len(plaintext) == tokenEncoding.EncodedLen(refreshTokenBytes), "token", "must be 32 bytes long")
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func New(userID int64, scope Scope, ttl time.Duration, size int) (*Token, error) {
	token := &Token{
		UserID:    userID,
		Scope:     scope,
		ExpiresAt: time.Now().Add(ttl),
	}

	randBytes := make([]byte, size)

	_, err := rand.Read(randBytes)
	if err != nil {
		return nil, err
	}

	token.Plaintext = tokenEncoding.EncodeToString(randBytes)

	hash := sha256.Sum256([]byte(token.Plaintext))

	token.Hash = hash[:]

	return token, nil
}

func NewVerification(userID int64, ttl time.Duration) (*Token, error) {
	return New(userID, Verification, ttl, verificationTokenBytes)
}

func NewRefresh(userID int64, ttl time.Duration) (*Token, error) {
	return New(userID, Refresh, ttl, refreshTokenBytes)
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

func (s *Store) DeleteTokenByTokenPlaintext(ctx context.Context, plaintext string, scope Scope) error {
	query := `DELETE FROM tokens WHERE token_hash = $1 AND scope = $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	hash := sha256.Sum256([]byte(plaintext))

	res, err := s.db.ExecContext(ctx, query, hash[:], scope)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrNothingToDelete
	}

	return nil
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
