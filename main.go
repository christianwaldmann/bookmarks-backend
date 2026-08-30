package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bookmarks-backend/database"
	"bookmarks-backend/handlers"
	"bookmarks-backend/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	dbPath := os.Getenv("BOOKMARKS_DB_PATH")
	if dbPath == "" {
		dbPath = "/database/bookmarks.db"
	}

	jwtSecret := os.Getenv("BOOKMARKS_JWT_SECRET")
	if jwtSecret == "" {
		secret := os.Getenv("BOOKMARKS_SECRET_KEY")
		if secret == "" {
			log.Fatal("BOOKMARKS_JWT_SECRET or BOOKMARKS_SECRET_KEY must be set")
		}
		jwtSecret = secret
	}

	allowedOrigin := os.Getenv("BOOKMARKS_FRONTEND_BASE_URL")
	if allowedOrigin == "" {
		allowedOrigin = "*"
	}

	if err := database.Init(dbPath); err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer database.Close()

	// Periodic cleanup of revoked tokens
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			middleware.CleanupRevokedTokens(database.DB)
		}
	}()

	secret := []byte(jwtSecret)
	authHandler := handlers.NewAuthHandler(database.DB, secret)
	bookmarkHandler := handlers.NewBookmarkHandler(database.DB)

	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", allowedOrigin)
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health check
	r.GET("/healthz", func(c *gin.Context) {
		c.String(200, "ok")
	})

	v1 := r.Group("/v1")
	{
		// Auth routes (no auth required)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Auth routes (auth required)
		authed := v1.Group("")
		authed.Use(middleware.AuthMiddleware(secret, database.DB))
		{
			authed.GET("/auth/user", authHandler.GetUser)
			authed.POST("/auth/logout", authHandler.Logout)
			authed.DELETE("/auth/delete", authHandler.DeleteUser)

			// Bookmark routes
			bookmarks := authed.Group("/bookmarks")
			{
				bookmarks.GET("", bookmarkHandler.List)
				bookmarks.POST("", bookmarkHandler.Create)
				bookmarks.GET("/:id", bookmarkHandler.Get)
				bookmarks.PUT("/:id", bookmarkHandler.Update)
				bookmarks.DELETE("/:id", bookmarkHandler.Delete)
			}
		}
	}

	// Graceful shutdown
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Println("shutting down...")
		database.Close()
		os.Exit(0)
	}()

	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	log.Printf("listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}