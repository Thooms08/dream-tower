package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"dreamtower/config"
	"dreamtower/model"
	"dreamtower/repository"

	"golang.org/x/oauth2"
)

// GoogleUserInfo holds the user profile data returned by Google's userinfo API.
type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// OAuthService handles Google OAuth2 flow logic.
type OAuthService struct {
	userRepo  *repository.UserRepository
	oauthRepo *repository.OAuthRepository
}

// NewOAuthService creates a new OAuthService with its dependencies.
func NewOAuthService() *OAuthService {
	return &OAuthService{
		userRepo:  repository.NewUserRepository(),
		oauthRepo: repository.NewOAuthRepository(),
	}
}

// GetGoogleAuthURL generates the Google OAuth2 authorization URL with a state token.
func (s *OAuthService) GetGoogleAuthURL(state string) string {
	return config.GoogleOAuthConfig.AuthCodeURL(
		state,
		oauth2.AccessTypeOffline,
		oauth2.ApprovalForce,
	)
}

// ExchangeCodeForToken exchanges the authorization code for an OAuth2 token.
func (s *OAuthService) ExchangeCodeForToken(ctx context.Context, code string) (*oauth2.Token, error) {
	token, err := config.GoogleOAuthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("failed to exchange code: %w", err)
	}
	return token, nil
}

// GetGoogleUserInfo fetches the authenticated user's profile from Google.
func (s *OAuthService) GetGoogleUserInfo(ctx context.Context, token *oauth2.Token) (*GoogleUserInfo, error) {
	client := config.GoogleOAuthConfig.Client(ctx, token)

	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google userinfo returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var userInfo GoogleUserInfo
	if err := json.Unmarshal(body, &userInfo); err != nil {
		return nil, fmt.Errorf("failed to parse user info: %w", err)
	}

	return &userInfo, nil
}

// FindOrCreateUser finds an existing user by Google ID or creates a new one.
// Returns the user and a boolean indicating whether the user was newly created.
func (s *OAuthService) FindOrCreateUser(googleUser *GoogleUserInfo, token *oauth2.Token) (*model.User, bool, error) {
	// Check if an OAuth account already exists for this Google user
	oauthAccount, err := s.oauthRepo.FindByProviderAndProviderUserID("google", googleUser.ID)

	if err == nil {
		// OAuth account found — load and return the associated user
		user, err := s.userRepo.FindByID(oauthAccount.UserID)
		if err != nil {
			return nil, false, fmt.Errorf("failed to load user for oauth account: %w", err)
		}

		// Update tokens in case they changed
		oauthAccount.AccessToken = token.AccessToken
		oauthAccount.RefreshToken = token.RefreshToken
		oauthAccount.TokenExpiry = &token.Expiry
		if err := s.oauthRepo.Update(oauthAccount); err != nil {
			return nil, false, fmt.Errorf("failed to update oauth tokens: %w", err)
		}

		// Sync avatar in case it changed
		user.AvatarURL = googleUser.Picture
		_ = s.userRepo.Update(user)

		return user, false, nil
	}

	// No OAuth account found — check if a user with this email already exists
	user, err := s.userRepo.FindByEmail(googleUser.Email)
	if err != nil {
		// User does not exist — create a new one
		user = &model.User{
			Name:      googleUser.Name,
			Email:     googleUser.Email,
			AvatarURL: googleUser.Picture,
			IsActive:  true,
		}
		if err := s.userRepo.Create(user); err != nil {
			return nil, false, fmt.Errorf("failed to create user: %w", err)
		}
	}

	// Create the OAuth account linked to this user
	newOAuthAccount := &model.OAuthAccount{
		UserID:         user.ID,
		Provider:       "google",
		ProviderUserID: googleUser.ID,
		AccessToken:    token.AccessToken,
		RefreshToken:   token.RefreshToken,
		TokenExpiry:    &token.Expiry,
	}
	if err := s.oauthRepo.Create(newOAuthAccount); err != nil {
		return nil, false, fmt.Errorf("failed to create oauth account: %w", err)
	}

	return user, true, nil
}
