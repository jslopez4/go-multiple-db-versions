package domain

import "context"

type User struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Password  string `json:"-"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type UserRepository interface {
	Save(ctx context.Context, user *User) error
	FetchAll(ctx context.Context) ([]*User, error)
	FetchById(ctx context.Context, id string) (*User, error)
}
