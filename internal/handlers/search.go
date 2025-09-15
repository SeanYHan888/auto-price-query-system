package handlers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"sort"
	"time"

	"auto-price-query-system/internal/models"
	"auto-price-query-system/internal/services"
	"github.com/gin-gonic/gin"
)

func SearchProducts(c *gin.Context) {
	var req models.SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.SearchResponse{
			Success: false,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	allProducts := []models.Product{}

	taobaoProducts := services.SearchTaobao(req.ProductName)
	allProducts = append(allProducts, taobaoProducts...)

	jdProducts := services.SearchJD(req.ProductName)
	allProducts = append(allProducts, jdProducts...)

	pddProducts := services.SearchPDD(req.ProductName)
	allProducts = append(allProducts, pddProducts...)

	allProducts = services.CleanAndDeduplicate(allProducts)

	timestamp := time.Now().Format("20060102_150405")
	rawFileName := fmt.Sprintf("raw_data_%s.xlsx", timestamp)
	rawFilePath := filepath.Join("exports", rawFileName)

	if err := services.GenerateExcel(allProducts, rawFilePath); err != nil {
		c.JSON(http.StatusInternalServerError, models.SearchResponse{
			Success: false,
			Message: "Failed to generate raw data file: " + err.Error(),
		})
		return
	}

	response := models.SearchResponse{
		Success:  true,
		Message:  "Search completed successfully",
		Products: allProducts,
		RawFile:  rawFileName,
	}

	if req.UseAI && len(req.Keywords) > 0 {
		filteredProducts := services.FilterWithAI(allProducts, req.Keywords)
		
		sort.Slice(filteredProducts, func(i, j int) bool {
			return filteredProducts[i].Price < filteredProducts[j].Price
		})
		
		if len(filteredProducts) > 10 {
			filteredProducts = filteredProducts[:10]
		}

		filteredFileName := fmt.Sprintf("filtered_data_%s.xlsx", timestamp)
		filteredFilePath := filepath.Join("exports", filteredFileName)

		if err := services.GenerateExcel(filteredProducts, filteredFilePath); err != nil {
			c.JSON(http.StatusInternalServerError, models.SearchResponse{
				Success: false,
				Message: "Failed to generate filtered data file: " + err.Error(),
			})
			return
		}

		response.Products = filteredProducts
		response.FilteredFile = filteredFileName
	}

	c.JSON(http.StatusOK, response)
}

func DownloadFile(c *gin.Context) {
	filename := c.Param("filename")
	filepath := filepath.Join("exports", filename)
	c.File(filepath)
}