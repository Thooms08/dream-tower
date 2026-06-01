package controller

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"

	"dreamtower/middleware"
	"dreamtower/service"
	"dreamtower/utils"

	"github.com/gin-gonic/gin"
)

// AuthController handles all authentication-related HTTP requests.
type AuthController struct {
	authService  *service.AuthService
	oauthService *service.OAuthService
}

// NewAuthController creates a new AuthController with its dependencies.
func NewAuthController() *AuthController {
	return &AuthController{
		authService:  service.NewAuthService(),
		oauthService: service.NewOAuthService(),
	}
}

// GoogleLogin godoc
// GET /api/auth/google
// Returns the Google OAuth2 authorization URL for the frontend to redirect to.
func (ctrl *AuthController) GoogleLogin(c *gin.Context) {
	// Generate a cryptographically random state token to prevent CSRF
	state, err := generateOAuthState()
	if err != nil {
		utils.InternalServerError(c, "Failed to generate state token")
		return
	}

	// Store state in a short-lived cookie for validation on callback
	c.SetCookie("oauth_state", state, 600, "/", "", false, true)

	authURL := ctrl.oauthService.GetGoogleAuthURL(state)

	utils.Success(c, "Google OAuth URL generated", gin.H{
		"url": authURL,
	})
}

// GoogleCallback godoc
// GET /api/auth/google/callback
// Handles the OAuth2 callback from Google, creates/updates the user, and returns a JWT.
func (ctrl *AuthController) GoogleCallback(c *gin.Context) {
	// Validate state to prevent CSRF attacks
	stateParam := c.Query("state")
	stateCookie, err := c.Cookie("oauth_state")
	if err != nil || stateParam != stateCookie {
		utils.Error(c, http.StatusBadRequest, "Invalid OAuth state. Possible CSRF attack.")
		return
	}

	// Clear the state cookie
	c.SetCookie("oauth_state", "", -1, "/", "", false, true)

	code := c.Query("code")
	if code == "" {
		utils.BadRequest(c, "Authorization code is missing")
		return
	}

	// Exchange authorization code for OAuth2 token
	token, err := ctrl.oauthService.ExchangeCodeForToken(c.Request.Context(), code)
	if err != nil {
		utils.InternalServerError(c, "Failed to exchange authorization code")
		return
	}

	// Fetch user profile from Google
	googleUser, err := ctrl.oauthService.GetGoogleUserInfo(c.Request.Context(), token)
	if err != nil {
		utils.InternalServerError(c, "Failed to fetch user info from Google")
		return
	}

	// Find or create the user in our database
	user, isNew, err := ctrl.oauthService.FindOrCreateUser(googleUser, token)
	if err != nil {
		utils.InternalServerError(c, "Failed to process user account")
		return
	}

	// Generate our own JWT for the frontend
	jwtToken, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		utils.InternalServerError(c, "Failed to generate token")
		return
	}

	message := "Login successful"
	if isNew {
		message = "Account created and login successful"
	}

	utils.Success(c, message, gin.H{
		"token": jwtToken,
		"user":  user,
	})
}

// RefreshToken godoc
// POST /api/auth/refresh
// Validates the current JWT and issues a new one with a fresh expiry.
func (ctrl *AuthController) RefreshToken(c *gin.Context) {
	var body struct {
		Token string `json:"token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		utils.BadRequest(c, "Field 'token' is required")
		return
	}

	newToken, user, err := ctrl.authService.RefreshUserToken(body.Token)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}

	utils.Success(c, "Token refreshed successfully", gin.H{
		"token": newToken,
		"user":  user,
	})
}

// Logout godoc
// POST /api/auth/logout
// Stateless logout — instructs the client to discard the token.
// For stateful invalidation, a token blacklist (Redis) can be added here later.
func (ctrl *AuthController) Logout(c *gin.Context) {
	// JWT is stateless; the client is responsible for discarding the token.
	// Future enhancement: add token to a Redis blacklist here.
	utils.Success(c, "Logged out successfully", nil)
}

// Me godoc
// GET /api/auth/me
// Returns the currently authenticated user's profile.
// Requires: AuthRequired middleware.
func (ctrl *AuthController) Me(c *gin.Context) {
	userID := middleware.GetAuthUserID(c)

	user, err := ctrl.authService.GetUserByID(userID)
	if err != nil {
		utils.Unauthorized(c, err.Error())
		return
	}

	utils.Success(c, "User profile retrieved", gin.H{
		"user": user,
	})
}

// generateOAuthState creates a cryptographically random base64-encoded state string.
func generateOAuthState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
