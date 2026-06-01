package repository

import (
	"dreamtower/config"
	"dreamtower/model"

	"gorm.io/gorm"
)

// UserRepository handles all database operations for the User model.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository using the loby_db connection.
func NewUserRepository() *UserRepository {
	return &UserRepository{db: config.DB.Loby}
}

// FindByID retrieves a user by their primary key.
func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	result := r.db.First(&user, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// FindByEmail retrieves a user by their email address.
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	result := r.db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

// Create inserts a new user record into the database.
func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// Update saves changes to an existing user record.
func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

// Delete soft-deletes a user by ID.
func (r *UserRepository) Delete(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}
