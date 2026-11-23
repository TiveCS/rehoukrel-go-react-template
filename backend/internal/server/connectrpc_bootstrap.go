package server

import (
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"connectrpc.com/validate"
	api "tivecs.my.id/template/api/auth"

	"github.com/labstack/echo/v5"
)

func BoostrapConnectRPC(e *echo.Echo) *connect.Server {
	mux := http.NewServeMux()
	server := connect.NewServer(validate.NewServerInterceptor())

	api.RegisterAuthServiceHandlerV1(server)

	connecthttp.Mount(mux, server)

	e.Any("*", echo.WrapHandler(mux))

	return server
}
