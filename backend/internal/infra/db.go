package infra

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"tivecs.my.id/template/entities"
	"tivecs.my.id/template/internal/server"
)

func LoadDatabase(env *server.Enviroment) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(env.DatabaseURL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	return db, nil
}

func AutoMigrateEntities(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&entities.User{}, &entities.Account{}, &entities.Session{},
	); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}
