package entities

import (
	"database/sql/driver"
	"fmt"
	"time"

	uuid "github.com/google/uuid"

	traits "tivecs.my.id/template/entities/traits"
)

type AccountProvider string

const (
	CredentialProvider AccountProvider = "credential"
	GoogleProvider     AccountProvider = "google"
	GitHubProvider     AccountProvider = "github"
)

func (p AccountProvider) Value() (driver.Value, error) {
	return string(p), nil
}

func (p *AccountProvider) Scan(value any) error {
	switch v := value.(type) {
	case string:
		*p = AccountProvider(v)
	case []byte:
		*p = AccountProvider(string(v))
	case nil:
		*p = ""
	default:
		return fmt.Errorf("cannot scan %T into AccountProvider", value)
	}

	return nil
}

type User struct {
	traits.UUIDEntity
	Name         string    `json:"name" gorm:"not null;"`
	Email        string    `json:"email" gorm:"not null; unique"`
	Image        string    `json:"image"`
	CreatedAt    time.Time `json:"created_at" gorm:"not null; autoCreateTime;"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"not null; autoUpdateTime"`
	UserAccounts []Account
}

type Account struct {
	traits.UUIDEntity
	UserID         uuid.UUID       `json:"user_id" gorm:"not null; type:uuid;"`
	Provider       AccountProvider `json:"provider" gorm:"not null;"`
	ProviderUserID string          `json:"provider_user_id"`
	Email          string          `json:"email" gorm:"not null;"`
	Password       string          `json:"password" gorm:"type:text"`
	CreatedAt      time.Time       `json:"created_at" gorm:"not null; autoCreateTime"`
	UpdatedAt      time.Time       `json:"updated_at" gorm:"not null; autoUpdateTime"`
	User           User
}
