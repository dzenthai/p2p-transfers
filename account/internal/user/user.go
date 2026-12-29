package user

import (
	"account/internal/token"
	"account/internal/validator"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var ErrUserNotFound = errors.New("user not found")
var ErrDuplicateEmail = errors.New("duplicate email error")
var ErrEditConflict = errors.New("edit conflict")

type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Password  password  `json:"-"`
	Verified  bool      `json:"verified"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Version   int       `json:"version"`
}

type password struct {
	plaintext *string
	hash      []byte
}

func ValidateEmail(v *validator.Validator, email string) {
	v.Check(email != "", "email", "must be provided")
	v.Check(validator.Matches(email, validator.EmailRX), "email", "must be a valid email address")
}

func ValidatePassword(v *validator.Validator, passPlaintext string) {
	v.Check(passPlaintext != "", "password", "must be provided")
	v.Check(len(passPlaintext) >= 8, "password", "must be at least 8 bytes long")
	v.Check(len(passPlaintext) <= 72, "password", "must not be more than 72 bytes long")
}

func (p *password) Set(plaintext string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), 12)
	if err != nil {
		return err
	}

	p.hash = hash
	p.plaintext = &plaintext

	return nil
}

func (p *password) Matches(plaintext string) (bool, error) {
	err := bcrypt.CompareHashAndPassword(p.hash, []byte(plaintext))
	if err != nil {
		switch {
		case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
			return false, nil
		default:
			return false, err
		}
	}
	return true, nil
}

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	query := `SELECT id, email, password_hash, verified, created_at, updated_at, version FROM users WHERE email = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var user User

	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password.hash,
		&user.Verified,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.Version,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrUserNotFound
		default:
			return nil, err
		}
	}

	return &user, nil
}

func (s *Store) GetUserByToken(ctx context.Context, plaintext string, scope token.Scope) (*User, error) {
	query := `
		SELECT id, email, password_hash, verified, created_at, updated_at, version
		FROM users
		INNER JOIN tokens
		ON users.id = tokens.user_id
		WHERE token_hash = $1
		AND scope = $2
		AND expires_at > $3`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	hash := sha256.Sum256([]byte(plaintext))

	args := []any{hash[:], scope, time.Now()}

	var user User

	err := s.db.QueryRowContext(ctx, query, args...).Scan(&user.ID,
		&user.Email,
		&user.Password.hash,
		&user.Verified,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.Version,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, ErrUserNotFound
		default:
			return nil, err
		}
	}

	return &user, nil
}

func (s *Store) Insert(user *User) error {
	query := `
		INSERT INTO users
		(email, password_hash)
    	VALUES($1, $2)
    	RETURNING id, verified, created_at, updated_at, version`

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.Email,
		user.Password.hash,
	).Scan(
		&user.ID,
		&user.Verified,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.Version,
	)

	if err != nil {
		pgErr, exist := errors.AsType[*pgconn.PgError](err)
		if exist && pgErr.Code == "23505" {
			return ErrDuplicateEmail
		}
		return err
	}

	return nil
}

func (s *Store) Update(ctx context.Context, user *User) error {
	query := `
		UPDATE users
		SET email = $1,
		password_hash = $2,
		verified = $3,
		created_at = $4,
		updated_at = NOW(),
		version = version + 1
		WHERE id = $5 AND version = $6
		RETURNING version`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	args := []any{
		&user.Email,
		&user.Password.hash,
		&user.Verified,
		&user.CreatedAt,
		&user.ID,
		&user.Version,
	}

	err := s.db.QueryRowContext(ctx, query, args...).Scan(&user.Version)
	if err != nil {
		pgErr, exist := errors.AsType[*pgconn.PgError](err)
		if exist && pgErr.Code == "23505" {
			return ErrDuplicateEmail
		}
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return ErrEditConflict
		default:
			return err
		}
	}

	return nil
}
