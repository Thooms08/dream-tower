package routes

import (
	"time"

	"dreamtower/controller"
	"dreamtower/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers all API routes on the given Gin engine.
func RegisterRoutes(r *gin.Engine) {
	// Apply global middleware
	r.Use(middleware.CORS())

	// Instantiate controllers
	authCtrl := controller.NewAuthController()
	userCtrl := controller.NewUserController()

	// API v1 group
	api := r.Group("/api")
	{
		// ── Auth Routes ──────────────────────────────────────────────────────
		auth := api.Group("/auth")
		{
			// Rate-limited login endpoints (10 requests per minute per IP)
			loginLimiter := middleware.RateLimit(10, time.Minute)

			// GET /api/auth/google — returns Google OAuth URL
			auth.GET("/google", loginLimiter, authCtrl.GoogleLogin)

			// GET /api/auth/google/callback — handles Google OAuth callback
			auth.GET("/google/callback", authCtrl.GoogleCallback)

			// POST /api/auth/refresh — refresh JWT token
			auth.POST("/refresh", loginLimiter, authCtrl.RefreshToken)

			// POST /api/auth/logout — logout (stateless)
			auth.POST("/logout", middleware.AuthRequired(), authCtrl.Logout)

			// GET /api/auth/me — get current user info
			auth.GET("/me", middleware.AuthRequired(), authCtrl.Me)
		}

		// ── User Routes (protected) ───────────────────────────────────────────
		user := api.Group("/user")
		user.Use(middleware.AuthRequired())
		{
			// GET /api/user/profile
			user.GET("/profile", userCtrl.GetProfile)
		}
	}

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Server is running",
		})
	})
}
