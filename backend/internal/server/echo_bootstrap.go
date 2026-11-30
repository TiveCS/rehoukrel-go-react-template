package server

import (
	"context"
	"net/http"
	"time"

	openapidocs "github.com/kohkimakimoto/echo-openapidocs/v5"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/gorm"
)

func BootstrapEcho(env *Enviroment, openAPISpec string, db *gorm.DB) (*echo.Echo, error) {
	e := echo.New()

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	BoostrapConnectRPC(e, db)

	openapidocs.ScalarDocuments(e, "/docs", openapidocs.ScalarConfig{
		Spec: openAPISpec,
	})

	sc := echo.StartConfig{
		Address: ":" + env.Port,
		BeforeServeFunc: func(s *http.Server) error {
			s.IdleTimeout = 10 * time.Second
			s.Protocols = new(http.Protocols)
			s.Protocols.SetHTTP1(true)
			s.Protocols.SetUnencryptedHTTP2(true)
			return nil
		},
	}

	if err := sc.Start(context.Background(), e); err != nil {
		e.Logger.Error("failed to start server", "error", err)
		return nil, err
	}

	return e, nil
}
