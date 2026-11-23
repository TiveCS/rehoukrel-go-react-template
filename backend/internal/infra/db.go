package infra

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"tivecs.my.id/template/internal/auth"
	"tivecs.my.id/template/internal/server"
)

func LoadDatabase(env *server.Enviroment) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(env.DatabaseURL), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func AutoMigrateEntities(db *gorm.DB) {
	db.AutoMigrate(
		&auth.User{}, &auth.Session{}, &auth.Account{},
	)
}
