package users

import (
	"context"
	"fmt"

	repo "github.com/3idey/ecom/internal/adapters/psql/sqlc"
	"github.com/3idey/ecom/internal/auth"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	CreateUser(ctx context.Context, arg repo.CreateUserParams) (repo.User, error)
	FindUserByID(ctx context.Context, id int64) (repo.User, error)
	FindUserByEmail(ctx context.Context, email string) (repo.User, error)
	UpdateUser(ctx context.Context, arg repo.UpdateUserParams) (repo.User, error)
	DeleteUser(ctx context.Context, id int64) (repo.User, error)
	Login(ctx context.Context, email, password string) (string, error)
}
type svc struct {
	repo repo.Querier
}

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

func (s *svc) CreateUser(ctx context.Context, arg repo.CreateUserParams) (repo.User, error) {
	// Hash the password before storing
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(arg.Password), bcrypt.DefaultCost)
	if err != nil {
		return repo.User{}, fmt.Errorf("failed to hash password: %w", err)
	}
	arg.Password = string(hashedPassword)

	return s.repo.CreateUser(ctx, arg)
}

func (s *svc) FindUserByID(ctx context.Context, id int64) (repo.User, error) {
	return s.repo.FindUserByID(ctx, id)
}

func (s *svc) FindUserByEmail(ctx context.Context, email string) (repo.User, error) {
	return s.repo.FindUserByEmail(ctx, email)
}

func (s *svc) UpdateUser(ctx context.Context, arg repo.UpdateUserParams) (repo.User, error) {
	// Hash the password if it's being updated
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(arg.Password), bcrypt.DefaultCost)
	if err != nil {
		return repo.User{}, fmt.Errorf("failed to hash password: %w", err)
	}
	arg.Password = string(hashedPassword)

	return s.repo.UpdateUser(ctx, arg)
}

func (s *svc) DeleteUser(ctx context.Context, id int64) (repo.User, error) {
	return s.repo.DeleteUser(ctx, id)
}

func (s *svc) Login(ctx context.Context, email, password string) (string, error) {
	// Find user by email
	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	// Compare password with hash
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	// Generate JWT token
	token, err := auth.GenerateToken(user.ID, user.IsAdmin)
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return token, nil
}
