// Package grpcapi — транспортный слой auth-service: преобразует
// gRPC-сообщения в вызовы бизнес-логики и обратно.
package grpcapi

import (
	"context"
	"time"

	authv1 "github.com/FITHI72/rentestate/gen/go/auth/v1"
	"github.com/FITHI72/rentestate/pkg/authctx"
	"github.com/FITHI72/rentestate/services/auth/internal/domain"
	"github.com/FITHI72/rentestate/services/auth/internal/service"
)

type Server struct {
	authv1.UnimplementedAuthServiceServer
	auth *service.Auth
}

func New(auth *service.Auth) *Server { return &Server{auth: auth} }

func (s *Server) Register(ctx context.Context, r *authv1.RegisterRequest) (*authv1.AuthResponse, error) {
	sess, err := s.auth.Register(ctx, service.RegisterInput{
		Email: r.GetEmail(), Password: r.GetPassword(), FullName: r.GetFullName(),
		Phone: r.GetPhone(), Role: roleToString(r.GetRole()),
	})
	if err != nil {
		return nil, err
	}
	return toAuthResponse(sess), nil
}

func (s *Server) Login(ctx context.Context, r *authv1.LoginRequest) (*authv1.AuthResponse, error) {
	sess, err := s.auth.Login(ctx, r.GetEmail(), r.GetPassword())
	if err != nil {
		return nil, err
	}
	return toAuthResponse(sess), nil
}

func (s *Server) GetUser(ctx context.Context, r *authv1.GetUserRequest) (*authv1.User, error) {
	u, err := s.auth.GetUser(ctx, r.GetId())
	if err != nil {
		return nil, err
	}
	return toPB(u), nil
}

func (s *Server) GetUsers(ctx context.Context, r *authv1.GetUsersRequest) (*authv1.GetUsersResponse, error) {
	users, err := s.auth.GetUsers(ctx, r.GetIds())
	if err != nil {
		return nil, err
	}
	resp := &authv1.GetUsersResponse{}
	for _, u := range users {
		resp.Users = append(resp.Users, toPB(u))
	}
	return resp, nil
}

func toAuthResponse(s *service.Session) *authv1.AuthResponse {
	return &authv1.AuthResponse{AccessToken: s.Token, ExpiresAt: s.ExpiresAt.Unix(), User: toPB(s.User)}
}

func toPB(u *domain.User) *authv1.User {
	return &authv1.User{
		Id: u.ID, Email: u.Email, FullName: u.FullName, Phone: u.Phone,
		Role: roleToPB(u.Role), CreatedAt: u.CreatedAt.Format(time.RFC3339),
	}
}

func roleToString(r authv1.Role) string {
	switch r {
	case authv1.Role_ROLE_TENANT:
		return authctx.RoleTenant
	case authv1.Role_ROLE_LANDLORD:
		return authctx.RoleLandlord
	case authv1.Role_ROLE_ADMIN:
		return authctx.RoleAdmin
	}
	return ""
}

func roleToPB(r string) authv1.Role {
	switch r {
	case authctx.RoleTenant:
		return authv1.Role_ROLE_TENANT
	case authctx.RoleLandlord:
		return authv1.Role_ROLE_LANDLORD
	case authctx.RoleAdmin:
		return authv1.Role_ROLE_ADMIN
	}
	return authv1.Role_ROLE_UNSPECIFIED
}
