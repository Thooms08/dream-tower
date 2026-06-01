package service

import (
	"errors"

	"dreamtower/model"
	"dreamtower/repository"
	"dreamtower/utils"
)

// AuthService handles authentication business logic.
type AuthService struct {
	userRepo *repository.UserRepository
}

// NewAuthService creates a new AuthService with its dependencies.
func NewAuthService() *AuthService {
	return &AuthService{
		userRepo: repository.NewUserRepository(),
	}
}

// GetUserByID retrieves a user by their ID.
func (s *AuthService) GetUserByID(id uint) (*model.User, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}
	return user, nil
}

// RefreshUserToken validates the provided JWT and issues a new one.
func (s *AuthService) RefreshUserToken(tokenString string) (string, *model.User, error) {
	// Validate the existing token
	claims, err := utils.ValidateToken(tokenString)
	if err != nil {
		return "", nil, errors.New("invalid or expired token")
	}

	// Ensure the user still exists and is active
	user, err := s.GetUserByID(claims.UserID)
	if err != nil {
		return "", nil, err
	}

	// Generate a fresh token
	newToken, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		return "", nil, errors.New("failed to generate token")
	}

	return newToken, user, nil
}
