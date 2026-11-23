package auth

import "time"

type User struct {
	ID            string    `json:"id" gorm:"primaryKey; type:uuid;"`
	Name          string    `json:"name" gorm:"not null;"`
	Email         string    `json:"email" gorm:"not null; unique; uniqueIndex;"`
	EmailVerified bool      `json:"email_verified" gorm:"not null"`
	Image         string    `json:"image"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime; not null"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime; not null"`
}

type Session struct {
	ID        string `json:"id" gorm:"primaryKey; type:uuid;"`
	UserID    string `json:"user_id" gorm:"not null; type:uuid;"`
	User      User
	Token     string    `json:"token" gorm:"not null; unique; uniqueIndex"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
	IpAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	CreatedAt time.Time `json:"created_at" gorm:"not null; autoCreateTime"`
	UpdatedAt time.Time `json:"updated_at" gorm:"not null; autoUpdateTime"`
}

type Account struct {
	ID                    string    `json:"id" gorm:"primaryKey; type:uuid;"`
	UserID                string    `json:"user_id" gorm:"not null; type:uuid"`
	AccountID             string    `json:"account_id" gorm:"not null"`
	ProviderID            string    `json:"provider_id" gorm:"not null"`
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at" gorm:"not null"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at" gorm:"not null"`
	Scope                 string    `json:"scope"`
	IdToken               string    `json:"id_token"`
	Password              string    `json:"password"`
	CreatedAt             string    `json:"created_at" gorm:"not null; autoCreateTime"`
	UpdatedAt             string    `json:"updated_at" gorm:"not null; autoUpdateTime"`
	User                  User
}
