package auth

import (
	"connectrpc.com/connect/v2"
)

var (
	ErrInvalidEmailOrPassword = connect.NewError(connect.CodeUnauthenticated, "invalid email or password")
	ErrInvalidSession         = connect.NewError(connect.CodeUnauthenticated, "invalid session")
	ErrSessionRevoked         = connect.NewError(connect.CodeUnauthenticated, "session revoked")
	ErrSessionExpired         = connect.NewError(connect.CodeUnauthenticated, "session expired")
	ErrTokenUsed              = connect.NewError(connect.CodeUnauthenticated, "token already used")
)
