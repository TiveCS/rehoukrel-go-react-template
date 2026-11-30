package main

import (
	_ "embed"
	"log"

	"tivecs.my.id/template/internal/infra"
	"tivecs.my.id/template/internal/server"
)

//go:embed gen/openapi.yaml
var openAPISpec string

func main() {
	env, err := server.LoadEnv()
	if err != nil {
		log.Fatal(err)
	}

	db, err := infra.LoadDatabase(env)
	if err != nil {
		log.Fatal(err)
	}
	if err := infra.AutoMigrateEntities(db); err != nil {
		log.Fatal(err)
	}

	if _, err := server.BootstrapEcho(env, openAPISpec, db); err != nil {
		log.Fatal(err)
	}
}
