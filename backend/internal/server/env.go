package server

import (
	"context"

	"github.com/joho/godotenv"
	"github.com/sethvargo/go-envconfig/v2"
)

type Enviroment struct {
	Port        string `env:"PORT" default:"8080"`
	DatabaseURL string `env:"DATABASE_URL, required"`
}

func LoadEnv() (*Enviroment, error) {
	if err := godotenv.Load(); err != nil {
		return nil, err
	}

	ctx := context.Background()

	e := &Enviroment{}

	if err := envconfig.Process(ctx, e); err != nil {
		return nil, err
	}

	return e, nil
}
