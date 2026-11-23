package main

import (
	_ "embed"

	"tivecs.my.id/template/internal/server"
)

//go:embed gen/openapi.yaml
var openAPISpec string

func main() {
	env, err := server.LoadEnv()
	if err != nil {
		panic(err)
	}

	if _, err := server.BootstrapEcho(env, openAPISpec); err != nil {
		panic(err)
	}
}
