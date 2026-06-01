package model

import (
	"time"

	"gorm.io/gorm"
)

// User represents a registered player in the game.
// All authentication data is stored in loby_db.
type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"                json:"id"`
	Name      string         `gorm:"type:varchar(100);not null"              json:"name"`
	Email     string         `gorm:"type:varchar(150);uniqueIndex;not null"  json:"email"`
	AvatarURL string         `gorm:"type:varchar(500)"                       json:"avatar_url"`
	IsActive  bool           `gorm:"default:true"                            json:"is_active"`
	CreatedAt time.Time      `                                               json:"created_at"`
	UpdatedAt time.Time      `                                               json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index"                                   json:"-"`

	// Associations
	OAuthAccounts []OAuthAccount `gorm:"foreignKey:UserID" json:"-"`
}

// TableName overrides the default GORM table name.
func (User) TableName() string {
	return "users"
}
