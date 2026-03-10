package ports

import (
	"context"

	"github.com/username/stretus-auth-service/internal/domain"
)

type AuthPort interface {
	// string ko badal kar *gocloak.JWT karein
	Authenticate(ctx context.Context, username, password string) (*domain.TokenResponse, error)
	ValidateToken(ctx context.Context, token string) (*domain.User, error)
	RegisterUser(ctx context.Context, req domain.RegisterRequest) (string, error)
	ExchangeGoogleCode(ctx context.Context, code string) (*domain.GoogleCallbackResponse, error)
	AssignRole(ctx context.Context, userID string, role string) error
	RefreshToken(ctx context.Context, refreshToken string) (*domain.TokenResponse, error)
	Logout(ctx context.Context, refreshToken string) error
}
