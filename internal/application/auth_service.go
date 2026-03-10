package application

import (
	"context"

	"github.com/username/stretus-auth-service/internal/domain"
	"github.com/username/stretus-auth-service/internal/ports"
)

type AuthService struct {
	repo ports.AuthPort
}

func NewAuthService(r ports.AuthPort) *AuthService {
	return &AuthService{repo: r}
}

// Iska return type bhi badaliye
func (s *AuthService) Login(ctx context.Context, username, password string) (*domain.TokenResponse, error) {
	return s.repo.Authenticate(ctx, username, password)
}

func (s *AuthService) VerifyUser(ctx context.Context, token string) (*domain.User, error) {
	return s.repo.ValidateToken(ctx, token)
}
func (s *AuthService) Register(ctx context.Context, req domain.RegisterRequest) (string, error) {
	return s.repo.RegisterUser(ctx, req)
}
func (s *AuthService) GoogleCallback(
	ctx context.Context,
	code string) (*domain.GoogleCallbackResponse, error) {
	return s.repo.ExchangeGoogleCode(ctx, code)
}
func (s *AuthService) AssignRole(
	ctx context.Context,
	userID string,
	role string) error {
	return s.repo.AssignRole(ctx, userID, role)
}

func (s *AuthService) RefreshToken(
	ctx context.Context,
	refreshToken string) (*domain.TokenResponse, error) {
	return s.repo.RefreshToken(ctx, refreshToken)
}

func (s *AuthService) Logout(
	ctx context.Context,
	refreshToken string) error {
	return s.repo.Logout(ctx, refreshToken)
}
