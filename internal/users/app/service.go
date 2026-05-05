package app

import (
	"context"
	"multiple-db-versions/internal/users/domain"
)

type userService struct {
	UserRepository domain.UserRepository
}

type UserService interface {
	Create(ctx context.Context, req *CreateUserRequest) (*domain.User, error)
	GetAll(ctx context.Context) ([]*domain.User, error)
	GetById(ctx context.Context, id string) (*domain.User, error)
}

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func NewUserService(repo domain.UserRepository) UserService {
	return &userService{
		UserRepository: repo,
	}
}

func (u *userService) Create(ctx context.Context, req *CreateUserRequest) (*domain.User, error) {
	user := &domain.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}
	err := u.UserRepository.Save(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (u *userService) GetAll(ctx context.Context) ([]*domain.User, error) {
	users, err := u.UserRepository.FetchAll(ctx)
	if err != nil {
		return nil, err
	}

	return users, nil
}

func (u *userService) GetById(ctx context.Context, id string) (*domain.User, error) {
	user, err := u.UserRepository.FetchById(ctx, id)
	if err != nil {
		return nil, err
	}

	return user, nil
}
