package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"auto-price-query-system/internal/api"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

//go:embed frontend/build/*
var frontendFS embed.FS

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Set to release mode for production
	gin.SetMode(gin.ReleaseMode)

	r := gin.Default()

	// CORS configuration for API calls
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"*"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept"}
	r.Use(cors.New(config))

	// Register API routes
	api.RegisterRoutes(r)

	// Serve static files from embedded filesystem
	frontendBuild, err := fs.Sub(frontendFS, "frontend/build")
	if err != nil {
		log.Fatal("Failed to get frontend build files:", err)
	}

	// Serve static files
	r.StaticFS("/static", http.FS(frontendBuild))
	
	// Serve index.html for all non-API routes (SPA support)
	r.NoRoute(func(c *gin.Context) {
		// If it's an API call, return 404
		if filepath.Ext(c.Request.URL.Path) != "" && filepath.Ext(c.Request.URL.Path) != ".html" {
			// Try to serve the file
			c.FileFromFS(c.Request.URL.Path[1:], http.FS(frontendBuild))
			return
		}
		// Otherwise serve index.html
		c.FileFromFS("index.html", http.FS(frontendBuild))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Application starting on port %s", port)
	log.Printf("Open http://localhost:%s in your browser", port)
	
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}