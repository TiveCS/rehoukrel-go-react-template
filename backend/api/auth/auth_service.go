package api

import (
	"context"
	"errors"

	"connectrpc.com/connect/v2"
	bcrypt "golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"tivecs.my.id/template/entities"
	authv1 "tivecs.my.id/template/gen/auth/v1"
	"tivecs.my.id/template/gen/auth/v1/authv1connect"
	"tivecs.my.id/template/gen/database"
)

type AuthService struct {
	DB *gorm.DB
}

// CredentialSignIn implements [authv1connect.AuthServiceHandler].
func (a *AuthService) CredentialSignIn(ctx context.Context, req *authv1.CredentialSignInRequest) (*authv1.CredentialSignInResponse, error) {
	account, err := gorm.G[*entities.Account](a.DB).Where(
		database.Account.Provider.Eq(entities.CredentialProvider),
		database.Account.Email.Eq(req.Email),
	).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, connect.NewError(connect.CodeUnauthenticated, "credentials not found")
		}
		return nil, err
	}

	if account == nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, "credentials not found")
	}

	return &authv1.CredentialSignInResponse{
		AccessToken: account.ID.String(),
	}, nil
}

// CredentialSignUp implements [authv1connect.AuthServiceHandler].
func (a *AuthService) CredentialSignUp(ctx context.Context, req *authv1.CredentialSignUpRequest) (*authv1.CredentialSignUpResponse, error) {
	existing, err := gorm.G[*entities.Account](a.DB).Where(
		database.Account.Email.Eq(req.Email),
	).First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if existing != nil {
		return nil, connect.NewError(connect.CodeAlreadyExists, "duplicate credentials")
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	account := &entities.Account{
		Provider: entities.CredentialProvider,
		Password: string(passHash),
		Email:    req.Email,
		User: entities.User{
			Name:  req.Name,
			Email: req.Email,
		},
	}

	err = gorm.G[entities.Account](a.DB).Create(ctx, account)
	if err != nil {
		return nil, err
	}

	return &authv1.CredentialSignUpResponse{
		AccessToken: account.ID.String(),
	}, nil
}

func RegisterAuthService(c *connect.Server, db *gorm.DB) *connect.Server {
	service := &AuthService{DB: db}
	authv1connect.RegisterAuthServiceHandler(c, service)
	return c
}
