package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"multiple-db-versions/internal/users/domain"
)

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) domain.UserRepository {
	return &repository{db: db}
}

func (r *repository) Save(ctx context.Context, user *domain.User) error {
	user.Id = newUUID()

	const q = `
		INSERT INTO users (id, name, email, password)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at`

	var createdAt, updatedAt time.Time
	err := r.db.QueryRowContext(ctx, q, user.Id, user.Name, user.Email, user.Password).
		Scan(&createdAt, &updatedAt)
	if err != nil {
		return fmt.Errorf("postgres: save user: %w", err)
	}

	user.CreatedAt = createdAt.Format(time.RFC3339)
	user.UpdatedAt = updatedAt.Format(time.RFC3339)
	return nil
}

func (r *repository) FetchAll(ctx context.Context) ([]*domain.User, error) {
	const q = `SELECT id, name, email, created_at, updated_at FROM users`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("postgres: fetch all users: %w", err)
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		u := &domain.User{}
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&u.Id, &u.Name, &u.Email, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("postgres: scan user: %w", err)
		}
		u.CreatedAt = createdAt.Format(time.RFC3339)
		u.UpdatedAt = updatedAt.Format(time.RFC3339)
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *repository) FetchById(ctx context.Context, id string) (*domain.User, error) {
	const q = `SELECT id, name, email, created_at, updated_at FROM users WHERE id = $1`

	u := &domain.User{}
	var createdAt, updatedAt time.Time
	err := r.db.QueryRowContext(ctx, q, id).
		Scan(&u.Id, &u.Name, &u.Email, &createdAt, &updatedAt)
	if err != nil {
		return nil, fmt.Errorf("postgres: fetch user by id: %w", err)
	}
	u.CreatedAt = createdAt.Format(time.RFC3339)
	u.UpdatedAt = updatedAt.Format(time.RFC3339)
	return u, nil
}

func newUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand failed: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant RFC 4122
	s := hex.EncodeToString(b)
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}
