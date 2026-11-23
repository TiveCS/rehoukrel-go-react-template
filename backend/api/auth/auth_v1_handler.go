package api

import (
	"context"
	"fmt"

	"connectrpc.com/connect/v2"
	authv1 "tivecs.my.id/template/gen/auth/v1"
	"tivecs.my.id/template/gen/auth/v1/authv1connect"
)

type AuthHandlerV1 struct{}

// Login implements [authv1connect.AuthServiceHandler].
func (a *AuthHandlerV1) Login(_ context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	return &authv1.LoginResponse{
		AccessToken: fmt.Sprintf("test, %s", req.Email),
	}, nil
}

func RegisterAuthServiceHandlerV1(c *connect.Server) *connect.Server {
	service := &AuthHandlerV1{}
	authv1connect.RegisterAuthServiceHandler(c, service)
	return c
}
