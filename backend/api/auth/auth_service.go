package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"connectrpc.com/connect/v2"
	bcrypt "golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"tivecs.my.id/template/entities"
	authv1 "tivecs.my.id/template/gen/auth/v1"
	"tivecs.my.id/template/gen/auth/v1/authv1connect"
	"tivecs.my.id/template/gen/database"
)

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

type AuthService struct {
	DB *gorm.DB
}

// RefreshToken implements [authv1connect.AuthServiceHandler].
func (a *AuthService) RefreshToken(context.Context, *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	panic("unimplemented")
}

// CredentialSignIn implements [authv1connect.AuthServiceHandler].
func (a *AuthService) CredentialSignIn(ctx context.Context, req *authv1.CredentialSignInRequest) (*authv1.CredentialSignInResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))

	account, err := gorm.G[entities.Account](a.DB).Where(
		database.Account.Provider.Eq(entities.CredentialProvider),
		database.Account.Email.Eq(email),
	).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Intentionally compare password with dummy to avoid timing attacks that can reveal if an account exists or not.
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
			return nil, connect.NewError(connect.CodeUnauthenticated, "invalid email or password")
		}
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(account.Password), []byte(req.Password))
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, "invalid email or password")
	}

	refreshToken, _, err := newSession(ctx, a.DB, account.UserID, "")
	if err != nil {
		return nil, err
	}

	return &authv1.CredentialSignInResponse{
		AccessToken:  account.ID.String(),
		RefreshToken: refreshToken,
	}, nil
}

// CredentialSignUp implements [authv1connect.AuthServiceHandler].
func (a *AuthService) CredentialSignUp(ctx context.Context, req *authv1.CredentialSignUpRequest) (*authv1.CredentialSignUpResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))

	acc, err := gorm.G[entities.Account](a.DB).Where(
		database.Account.Provider.Eq(entities.CredentialProvider),
		database.Account.Email.Eq(email),
	).First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	if acc.ID != uuid.Nil {
		return nil, connect.NewError(connect.CodeAlreadyExists, "account already exists")
	}

	targetUser, err := gorm.G[entities.User](a.DB).Where(
		database.User.Email.Eq(email),
	).First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		targetUser = entities.User{
			Email: req.Email,
			Name:  req.Name,
		}
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	account := &entities.Account{
		Provider: entities.CredentialProvider,
		Password: string(passHash),
		Email:    req.Email,
		User:     targetUser,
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

func newRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newExpiryTime() *time.Time {
	expiry := time.Now().Add(7 * 24 * time.Hour).UTC()
	return &expiry
}

func prepareSessionPayload() (refreshToken string, familyID uuid.UUID, expiredAt *time.Time, err error) {
	familyID, err = uuid.NewV7()
	if err != nil {
		return "", uuid.Nil, nil, err
	}

	refreshToken, err = newRefreshToken()
	if err != nil {
		return "", uuid.Nil, nil, err
	}

	expiredAt = newExpiryTime()

	return refreshToken, familyID, expiredAt, nil
}

func newSession(ctx context.Context, db *gorm.DB, userID uuid.UUID, userAgent string) (string, *entities.Session, error) {
	refreshToken, familyID, expiredAt, err := prepareSessionPayload()
	if err != nil {
		return "", nil, err
	}

	session := &entities.Session{
		FamilyID:         familyID,
		UserID:           userID,
		ExpiresAt:        *expiredAt,
		RefreshTokenHash: hashToken(refreshToken),
		UserAgent:        userAgent,
	}

	if err := gorm.G[entities.Session](db).Create(ctx, session); err != nil {
		return "", nil, err
	}

	return refreshToken, session, nil
}

func revokeSessions(ctx context.Context, db *gorm.DB, familyID uuid.UUID) error {
	now := time.Now().UTC()

	_, err := gorm.G[entities.Session](db).
		Where(database.Session.FamilyID.Eq(familyID), database.Session.RevokedAt.IsNull()).
		Set(database.Session.RevokedAt.Set(now)).
		Update(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	return nil
}

func refreshSession(ctx context.Context, db *gorm.DB, refreshToken string, userAgent string) (string, *entities.Session, error) {
	oldSession, err := gorm.G[entities.Session](db).Where(
		database.Session.RefreshTokenHash.Eq(hashToken(refreshToken)),
	).First(ctx)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil, err
	}

	now := time.Now().UTC()

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil, connect.NewError(connect.CodeUnauthenticated, "invalid session")
	}

	if oldSession.RevokedAt != nil {
		return "", nil, connect.NewError(connect.CodeUnauthenticated, "session revoked")
	}

	if oldSession.ExpiresAt.Before(now) {
		return "", nil, connect.NewError(connect.CodeUnauthenticated, "session expired")
	}

	if oldSession.UsedAt != nil {
		err := revokeSessions(ctx, db, oldSession.FamilyID)
		if err != nil {
			return "", nil, err
		}
		return "", nil, connect.NewError(connect.CodeUnauthenticated, "token used. please login again")
	}

	newRefreshToken, err := newRefreshToken()
	if err != nil {
		return "", nil, err
	}

	newSession := &entities.Session{
		UserID:           oldSession.UserID,
		FamilyID:         oldSession.FamilyID,
		RefreshTokenHash: hashToken(newRefreshToken),
		UserAgent:        userAgent,
		ExpiresAt:        oldSession.ExpiresAt,
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		if err = gorm.G[entities.Session](tx).Create(ctx, newSession); err != nil {
			return err
		}

		rows, err := gorm.G[entities.Session](tx).
			Where(database.Session.ID.Eq(oldSession.ID)).
			Set(database.Session.UsedAt.Set(now)).
			Update(ctx)
		if err != nil {
			return err
		}

		if rows == 0 {
			err := revokeSessions(ctx, tx, oldSession.FamilyID)
			if err != nil {
				return err
			}
			return errors.New("token used. please login again.")
		}

		return nil
	})
	if err != nil {
		return "", nil, err
	}

	return newRefreshToken, newSession, nil
}
