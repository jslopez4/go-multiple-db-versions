package oracle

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

// Save inserts a new user. Oracle does not support RETURNING in plain SQL via
// database/sql, so we generate the UUID in Go, insert it as RAW(16) via
// HEXTORAW, and then read back the DB-generated timestamps with a SELECT.
func (r *repository) Save(ctx context.Context, user *domain.User) error {
	rawID, uuidStr := newUUIDRaw()
	user.Id = uuidStr

	const insert = `
		INSERT INTO users (id, name, email, password)
		VALUES (HEXTORAW(:1), :2, :3, :4)`

	if _, err := r.db.ExecContext(ctx, insert, hex.EncodeToString(rawID), user.Name, user.Email, user.Password); err != nil {
		return fmt.Errorf("oracle: save user: %w", err)
	}

	const sel = `SELECT created_at, updated_at FROM users WHERE id = HEXTORAW(:1)`
	var createdAt, updatedAt time.Time
	err := r.db.QueryRowContext(ctx, sel, hex.EncodeToString(rawID)).Scan(&createdAt, &updatedAt)
	if err != nil {
		return fmt.Errorf("oracle: save user - read timestamps: %w", err)
	}
	user.CreatedAt = createdAt.Format(time.RFC3339)
	user.UpdatedAt = updatedAt.Format(time.RFC3339)
	return nil
}

func (r *repository) FetchAll(ctx context.Context) ([]*domain.User, error) {
	const q = `SELECT RAWTOHEX(id), name, email, created_at, updated_at FROM users`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("oracle: fetch all users: %w", err)
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		u := &domain.User{}
		var rawHex string
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&rawHex, &u.Name, &u.Email, &createdAt, &updatedAt); err != nil {
			return nil, fmt.Errorf("oracle: scan user: %w", err)
		}
		u.Id = hexToUUID(rawHex)
		u.CreatedAt = createdAt.Format(time.RFC3339)
		u.UpdatedAt = updatedAt.Format(time.RFC3339)
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *repository) FetchById(ctx context.Context, id string) (*domain.User, error) {
	clean := stripDashes(id)
	const q = `SELECT RAWTOHEX(id), name, email, created_at, updated_at FROM users WHERE id = HEXTORAW(:1)`

	u := &domain.User{}
	var rawHex string
	var createdAt, updatedAt time.Time
	err := r.db.QueryRowContext(ctx, q, clean).Scan(&rawHex, &u.Name, &u.Email, &createdAt, &updatedAt)
	if err != nil {
		return nil, fmt.Errorf("oracle: fetch user by id: %w", err)
	}
	u.Id = hexToUUID(rawHex)
	u.CreatedAt = createdAt.Format(time.RFC3339)
	u.UpdatedAt = updatedAt.Format(time.RFC3339)
	return u, nil
}

// newUUIDRaw returns a UUID v4 as raw bytes and as a standard UUID string.
func newUUIDRaw() ([]byte, string) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand failed: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return b, hexToUUID(hex.EncodeToString(b))
}

// hexToUUID converts a 32-char hex string to standard UUID format (8-4-4-4-12).
func hexToUUID(s string) string {
	if len(s) != 32 {
		return s
	}
	return s[0:8] + "-" + s[8:12] + "-" + s[12:16] + "-" + s[16:20] + "-" + s[20:]
}

func stripDashes(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '-' {
			out = append(out, s[i])
		}
	}
	return string(out)
}
