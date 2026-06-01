package model

import (
	"time"

	"gorm.io/gorm"
)

// OAuthAccount stores the OAuth provider credentials linked to a User.
// One user can have multiple OAuth providers (e.g., Google, future: Discord).
type OAuthAccount struct {
	ID             uint           `gorm:"primaryKey;autoIncrement"           json:"id"`
	UserID         uint           `gorm:"not null;index"                     json:"user_id"`
	Provider       string         `gorm:"type:varchar(50);not null"          json:"provider"`  // e.g. "google"
	ProviderUserID string         `gorm:"type:varchar(100);not null"         json:"provider_user_id"`
	AccessToken    string         `gorm:"type:text"                          json:"-"`
	RefreshToken   string         `gorm:"type:text"                          json:"-"`
	TokenExpiry    *time.Time     `                                          json:"-"`
	CreatedAt      time.Time      `                                          json:"created_at"`
	UpdatedAt      time.Time      `                                          json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index"                              json:"-"`

	// Associations
	User User `gorm:"foreignKey:UserID" json:"-"`
}

// TableName overrides the default GORM table name.
func (OAuthAccount) TableName() string {
	return "oauth_accounts"
}
