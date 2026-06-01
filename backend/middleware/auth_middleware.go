package middleware

import (
	"strings"

	"dreamtower/utils"

	"github.com/gin-gonic/gin"
)

// ContextKeyUserID is the key used to store the authenticated user's ID in the Gin context.
const ContextKeyUserID = "user_id"

// ContextKeyUserEmail is the key used to store the authenticated user's email in the Gin context.
const ContextKeyUserEmail = "user_email"

// AuthRequired is a Gin middleware that validates the JWT Bearer token.
// On success, it stores user_id and user_email in the request context.
// On failure, it aborts with 401 Unauthorized.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.Unauthorized(c, "Authorization header is required")
			c.Abort()
			return
		}

		// Expect format: "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			utils.Unauthorized(c, "Invalid authorization header format. Use: Bearer <token>")
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			utils.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		// Store claims in context for downstream handlers
		c.Set(ContextKeyUserID, claims.UserID)
		c.Set(ContextKeyUserEmail, claims.Email)

		c.Next()
	}
}

// GetAuthUserID extracts the authenticated user's ID from the Gin context.
// Returns 0 if not found (should not happen after AuthRequired middleware).
func GetAuthUserID(c *gin.Context) uint {
	id, _ := c.Get(ContextKeyUserID)
	userID, _ := id.(uint)
	return userID
}

// GetAuthUserEmail extracts the authenticated user's email from the Gin context.
func GetAuthUserEmail(c *gin.Context) string {
	email, _ := c.Get(ContextKeyUserEmail)
	userEmail, _ := email.(string)
	return userEmail
}
