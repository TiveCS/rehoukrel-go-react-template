package server

import (
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/validate"
	api "tivecs.my.id/template/api/auth"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func BoostrapConnectRPC(e *echo.Echo, db *gorm.DB) *connect.Server {
	mux := http.NewServeMux()
	server := connect.NewServer(validate.NewServerInterceptor())

	api.RegisterAuthService(server, db)

	connecthttp.Mount(mux, server)

	e.Any("*", echo.WrapHandler(mux))

	return server
}
