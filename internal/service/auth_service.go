package service

import (
	"context"
	"errors"
	"strings"

	"gorm-users-crud/internal/auth"
	"gorm-users-crud/internal/dto"
	"gorm-users-crud/internal/model"
	"gorm-users-crud/internal/repository"
)

var (
	ErrAuthValidation     = errors.New("auth validation error")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type AuthService interface {
	Register(ctx context.Context, request dto.RegisterRequest) error
	Login(ctx context.Context, request dto.LoginRequest) (*dto.AuthResponse, error)
}

type authService struct {
	repo repository.UserRepository
	jwt  *auth.JWTManager
}

func NewAuthService(repo repository.UserRepository, jwt *auth.JWTManager) AuthService {
	return &authService{repo: repo, jwt: jwt}
}

func (s *authService) Register(ctx context.Context, request dto.RegisterRequest) error {
	email := normalizeEmail(request.Email)
	password := strings.TrimSpace(request.Password)
	if email == "" || password == "" {
		return ErrAuthValidation
	}

	exists, err := s.repo.ExistsByEmail(ctx, email, 0)
	if err != nil {
		return err
	}
	if exists {
		return ErrEmailExists
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}

	role := strings.TrimSpace(request.Role)
	if role == "" {
		role = "user"
	}
	if role != "user" && role != "admin" {
		return ErrAuthValidation
	}

	user := &model.User{
		Email:        email,
		PasswordHash: passwordHash,
		FirstName:    strings.TrimSpace(request.FirstName),
		LastName:     strings.TrimSpace(request.LastName),
		Role:         role,
		IsActive:     true,
	}

	return s.repo.Create(ctx, user)
}

func (s *authService) Login(ctx context.Context, request dto.LoginRequest) (*dto.AuthResponse, error) {
	email := normalizeEmail(request.Email)
	password := strings.TrimSpace(request.Password)
	if email == "" || password == "" {
		return nil, ErrAuthValidation
	}

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if !auth.CheckPassword(password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	token, err := s.jwt.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponse{AccessToken: token}, nil
}
