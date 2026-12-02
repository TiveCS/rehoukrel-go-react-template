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
	Email        string    `json:"email" gorm:"not null; unique; uniqueIndex;"`
	Image        string    `json:"image"`
	CreatedAt    time.Time `json:"created_at" gorm:"not null; autoCreateTime;"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"not null; autoUpdateTime"`
	UserAccounts []Account
	Sessions     []Session
}

type Account struct {
	traits.UUIDEntity
	UserID         uuid.UUID       `json:"user_id" gorm:"not null; type:uuid; index"`
	Provider       AccountProvider `json:"provider" gorm:"not null;"`
	ProviderUserID string          `json:"provider_user_id"`
	Email          string          `json:"email" gorm:"not null; index"`
	Password       string          `json:"password" gorm:"type:text"`
	CreatedAt      time.Time       `json:"created_at" gorm:"not null; autoCreateTime"`
	UpdatedAt      time.Time       `json:"updated_at" gorm:"not null; autoUpdateTime"`
	User           User
}

type Session struct {
	traits.UUIDEntity
	UserID           uuid.UUID  `json:"user_id" gorm:"not null; type:uuid; index"`
	FamilyID         uuid.UUID  `json:"family_id" gorm:"not null; type:uuid; index"`
	RefreshTokenHash string     `json:"refresh_token_hash" gorm:"not null; uniqueIndex"`
	UserAgent        string     `json:"user_agent"`
	UsedAt           *time.Time `json:"used_at"`
	RevokedAt        *time.Time `json:"revoked_at"`
	ExpiresAt        time.Time  `json:"expires_at" gorm:"not null;"`
	CreatedAt        time.Time  `json:"created_at" gorm:"not null; autoCreateTime"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"not null; autoUpdateTime"`
	User             User
}
