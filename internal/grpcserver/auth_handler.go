package grpcserver

import (
	"context"
	"errors"

	"github.com/IvanOplesnin/GRPCGOLANG.git/gen/authv1"
	"github.com/IvanOplesnin/GRPCGOLANG.git/internal/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Auther interface {
	Register(ctx context.Context, user domain.AuthUser) (string, error)
	Login(ctx context.Context, user domain.AuthUser) (string, error)
}

type AuthServer struct {
	authv1.UnimplementedAuthServiceServer
	svc Auther
}

func NewAuthServer(svc Auther) *AuthServer {
	return &AuthServer{svc: svc}
}

func mapAuthErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, domain.ErrUserExist):
		return status.Error(codes.AlreadyExists, "login exist")
	case errors.Is(err, domain.ErrInvalidCredential):
		return status.Error(codes.Unauthenticated, "invalid login or password")
	case errors.Is(err, domain.ErrUnavailable):
		return status.Error(codes.Unavailable, "service unavailable")
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}

func (a *AuthServer) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.AuthResponse, error) {
	login := req.GetLogin()
	password := req.GetPassword()

	if login == "" {
		return nil, status.Error(codes.InvalidArgument, "empty login")
	}
	if password == "" {
		return nil, status.Error(codes.InvalidArgument, "empty password")
	}

	token, err := a.svc.Register(ctx, domain.AuthUser{Login: login, Password: password})
	if err != nil {
		return nil, mapAuthErr(err)
	}

	return &authv1.AuthResponse{AccessToken: token}, nil
}

func (a *AuthServer) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.AuthResponse, error) {
	login := req.GetLogin()
	password := req.GetPassword()

	if login == "" {
		return nil, status.Error(codes.InvalidArgument, "empty login")
	}
	if password == "" {
		return nil, status.Error(codes.InvalidArgument, "empty password")
	}

	token, err := a.svc.Login(ctx, domain.AuthUser{Login: login, Password: password})
	if err != nil {
		return nil, mapAuthErr(err)
	}

	return &authv1.AuthResponse{AccessToken: token}, nil
}