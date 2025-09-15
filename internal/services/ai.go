package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"auto-price-query-system/internal/models"
)

type DeepSeekRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type DeepSeekResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func FilterWithAI(products []models.Product, keywords []string) []models.Product {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		return filterLocally(products, keywords)
	}
	
	prompt := buildPrompt(products, keywords)
	
	request := DeepSeekRequest{
		Model: "deepseek-chat",
		Messages: []Message{
			{
				Role:    "system",
				Content: "你是一个产品筛选助手。请根据用户提供的关键词，从产品列表中筛选出最符合条件的产品。返回JSON格式的产品ID列表。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}
	
	jsonData, err := json.Marshal(request)
	if err != nil {
		return filterLocally(products, keywords)
	}
	
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	
	req, err := http.NewRequest("POST", "https://api.deepseek.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return filterLocally(products, keywords)
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)
	
	resp, err := client.Do(req)
	if err != nil {
		return filterLocally(products, keywords)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return filterLocally(products, keywords)
	}
	
	var deepseekResp DeepSeekResponse
	if err := json.Unmarshal(body, &deepseekResp); err != nil {
		return filterLocally(products, keywords)
	}
	
	if len(deepseekResp.Choices) == 0 {
		return filterLocally(products, keywords)
	}
	
	var productIDs []string
	content := deepseekResp.Choices[0].Message.Content
	if err := json.Unmarshal([]byte(content), &productIDs); err != nil {
		return filterLocally(products, keywords)
	}
	
	filteredProducts := []models.Product{}
	for _, product := range products {
		for _, id := range productIDs {
			if product.ID == id {
				filteredProducts = append(filteredProducts, product)
				break
			}
		}
	}
	
	if len(filteredProducts) == 0 {
		return filterLocally(products, keywords)
	}
	
	return filteredProducts
}

func buildPrompt(products []models.Product, keywords []string) string {
	productsJSON, _ := json.MarshalIndent(products, "", "  ")
	
	return fmt.Sprintf(`请根据以下关键词筛选产品：
关键词：%s

产品列表：
%s

请返回符合关键词条件的产品ID列表，格式为JSON数组，例如：["id1", "id2", "id3"]
优先选择：
1. 名称或描述中包含所有关键词的产品
2. 价格较低的产品
3. 销量较高的产品

只返回JSON数组，不要包含其他文字说明。`,
		strings.Join(keywords, ", "),
		string(productsJSON))
}

func filterLocally(products []models.Product, keywords []string) []models.Product {
	if len(keywords) == 0 {
		return products
	}
	
	filtered := []models.Product{}
	
	for _, product := range products {
		searchText := strings.ToLower(product.Name + " " + product.Description)
		matched := true
		
		for _, keyword := range keywords {
			if !strings.Contains(searchText, strings.ToLower(keyword)) {
				matched = false
				break
			}
		}
		
		if matched {
			filtered = append(filtered, product)
		}
	}
	
	if len(filtered) == 0 {
		for _, product := range products {
			searchText := strings.ToLower(product.Name + " " + product.Description)
			matchCount := 0
			
			for _, keyword := range keywords {
				if strings.Contains(searchText, strings.ToLower(keyword)) {
					matchCount++
				}
			}
			
			if matchCount > 0 {
				filtered = append(filtered, product)
			}
		}
	}
	
	return filtered
}