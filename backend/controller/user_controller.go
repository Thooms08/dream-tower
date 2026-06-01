package controller

import (
	"dreamtower/middleware"
	"dreamtower/service"
	"dreamtower/utils"

	"github.com/gin-gonic/gin"
)

// UserController handles user-related HTTP requests.
type UserController struct {
	authService *service.AuthService
}

// NewUserController creates a new UserController with its dependencies.
func NewUserController() *UserController {
	return &UserController{
		authService: service.NewAuthService(),
	}
}

// GetProfile godoc
// GET /api/user/profile
// Returns the authenticated user's full profile.
// Requires: AuthRequired middleware.
func (ctrl *UserController) GetProfile(c *gin.Context) {
	userID := middleware.GetAuthUserID(c)

	user, err := ctrl.authService.GetUserByID(userID)
	if err != nil {
		utils.NotFound(c, "User not found")
		return
	}

	utils.Success(c, "Profile retrieved successfully", gin.H{
		"user": user,
	})
}
