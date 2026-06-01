package repository

import (
	"dreamtower/config"
	"dreamtower/model"

	"gorm.io/gorm"
)

// OAuthRepository handles all database operations for the OAuthAccount model.
type OAuthRepository struct {
	db *gorm.DB
}

// NewOAuthRepository creates a new OAuthRepository using the loby_db connection.
func NewOAuthRepository() *OAuthRepository {
	return &OAuthRepository{db: config.DB.Loby}
}

// FindByProviderAndProviderUserID retrieves an OAuth account by provider name and provider's user ID.
func (r *OAuthRepository) FindByProviderAndProviderUserID(provider, providerUserID string) (*model.OAuthAccount, error) {
	var account model.OAuthAccount
	result := r.db.
		Where("provider = ? AND provider_user_id = ?", provider, providerUserID).
		First(&account)
	if result.Error != nil {
		return nil, result.Error
	}
	return &account, nil
}

// FindByUserID retrieves all OAuth accounts linked to a user.
func (r *OAuthRepository) FindByUserID(userID uint) ([]model.OAuthAccount, error) {
	var accounts []model.OAuthAccount
	result := r.db.Where("user_id = ?", userID).Find(&accounts)
	return accounts, result.Error
}

// Create inserts a new OAuth account record.
func (r *OAuthRepository) Create(account *model.OAuthAccount) error {
	return r.db.Create(account).Error
}

// Update saves changes to an existing OAuth account record.
func (r *OAuthRepository) Update(account *model.OAuthAccount) error {
	return r.db.Save(account).Error
}
