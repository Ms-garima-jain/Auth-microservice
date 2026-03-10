package server

import (
	"context"

	"github.com/username/stretus-auth-service/internal/application"
	"github.com/username/stretus-auth-service/internal/domain"
	pb "github.com/username/stretus-auth-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthGRPCServer struct {
	service *application.AuthService
	pb.UnimplementedAuthServiceServer
}

func NewAuthGRPCServer(
	svc *application.AuthService) *AuthGRPCServer {
	return &AuthGRPCServer{service: svc}
}

// Login
func (s *AuthGRPCServer) Login(
	ctx context.Context,
	req *pb.LoginRequest) (*pb.LoginResponse, error) {

	token, err := s.service.Login(
		ctx,
		req.Username,
		req.Password)
	if err != nil {
		return nil, status.Error(
			codes.Unauthenticated,
			"Invalid credentials")
	}

	return &pb.LoginResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    int32(token.ExpiresIn),
		TokenType:    token.TokenType,
	}, nil
}

// Register
func (s *AuthGRPCServer) Register(
	ctx context.Context,
	req *pb.RegisterRequest) (*pb.RegisterResponse, error) {

	userID, err := s.service.Register(
		ctx,
		domain.RegisterRequest{
			Username: req.Username,
			Email:    req.Email,
			Password: req.Password,
		})
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"Registration failed")
	}

	return &pb.RegisterResponse{
		Message: "Registration successful",
		UserId:  userID,
	}, nil
}

// Verify Token
func (s *AuthGRPCServer) VerifyToken(
	ctx context.Context,
	req *pb.VerifyTokenRequest) (*pb.VerifyTokenResponse, error) {

	user, err := s.service.VerifyUser(
		ctx,
		req.Token)
	if err != nil {
		return nil, status.Error(
			codes.Unauthenticated,
			"Invalid token")
	}

	return &pb.VerifyTokenResponse{
		UserId:      user.ID,
		Username:    user.Username,
		Email:       user.Email,
		Permissions: user.Permissions,
		Valid:       true,
	}, nil
}

// Refresh Token
func (s *AuthGRPCServer) RefreshToken(
	ctx context.Context,
	req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {

	token, err := s.service.RefreshToken(
		ctx,
		req.RefreshToken)
	if err != nil {
		return nil, status.Error(
			codes.Unauthenticated,
			"Invalid refresh token")
	}

	return &pb.RefreshTokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    int32(token.ExpiresIn),
	}, nil
}

// Logout
func (s *AuthGRPCServer) Logout(
	ctx context.Context,
	req *pb.LogoutRequest) (*pb.LogoutResponse, error) {

	err := s.service.Logout(
		ctx,
		req.RefreshToken)
	if err != nil {
		return nil, status.Error(
			codes.Internal,
			"Logout failed")
	}

	return &pb.LogoutResponse{
		Message: "Logout successful",
	}, nil
}
