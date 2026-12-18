package auth

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Credentials struct {
	UserID          int
	Username        string
	PasswordHash    string
	Email           string
	IsEmailVerified bool
	CreatedAt       time.Time
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateCredentials(ctx context.Context, username, password, email string) (int, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	var id int
	err = r.db.QueryRow(ctx,
		`INSERT INTO users (username, password_hash, email)
		 VALUES ($1, $2, $3) RETURNING user_id`,
		username, string(hash), email).Scan(&id)

	return id, err
}

func (r *Repository) FindByUsername(ctx context.Context, username string) (*Credentials, error) {
	var c Credentials
	err := r.db.QueryRow(ctx,
		`SELECT user_id, username, password_hash, email, is_email_verified, created_at
		FROM users WHERE LOWER(username)=LOWER($1)`, username).
		Scan(&c.UserID, &c.Username, &c.PasswordHash, &c.Email, &c.IsEmailVerified, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) FindByID(ctx context.Context, userID int) (*Credentials, error) {
	var c Credentials
	err := r.db.QueryRow(ctx,
		`SELECT user_id, username, password_hash, email, is_email_verified, created_at
		 FROM users WHERE user_id=$1`, userID).
		Scan(&c.UserID, &c.Username, &c.PasswordHash, &c.Email, &c.IsEmailVerified, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) DeleteUser(ctx context.Context, userID int) error {
    _, err := r.db.Exec(ctx, `DELETE FROM users WHERE user_id=$1`, userID)
    return err
}

func (r *Repository) UpdatePasswordHash(ctx context.Context, userID int, passwordHash string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET password_hash = $1 WHERE user_id = $2`,
		passwordHash, userID)
	return err
}