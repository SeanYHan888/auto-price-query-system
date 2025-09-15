package api

import (
	"auto-price-query-system/internal/handlers"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/search", handlers.SearchProducts)
		api.GET("/download/:filename", handlers.DownloadFile)
	}
}