package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"auto-price-query-system/internal/models"
)

func SearchTaobao(productName string) []models.Product {
	products := []models.Product{}
	
	mockData := []models.Product{
		{
			ID:          "tb_001",
			Name:        productName + " - 官方旗舰店",
			Price:       2999.00,
			Platform:    "淘宝",
			URL:         "https://item.taobao.com/item.htm?id=001",
			Image:       "https://img.alicdn.com/sample.jpg",
			Shop:        "品牌官方旗舰店",
			Sales:       15000,
			Description: "正品保证，全国联保",
		},
		{
			ID:          "tb_002",
			Name:        productName + " - 促销版",
			Price:       2799.00,
			Platform:    "淘宝",
			URL:         "https://item.taobao.com/item.htm?id=002",
			Image:       "https://img.alicdn.com/sample2.jpg",
			Shop:        "数码专营店",
			Sales:       8500,
			Description: "限时特价，数量有限",
		},
	}
	
	return append(products, mockData...)
}

func SearchJD(productName string) []models.Product {
	products := []models.Product{}
	
	mockData := []models.Product{
		{
			ID:          "jd_001",
			Name:        productName + " - 京东自营",
			Price:       3099.00,
			Platform:    "京东",
			URL:         "https://item.jd.com/001.html",
			Image:       "https://img.jd.com/sample.jpg",
			Shop:        "京东自营",
			Sales:       20000,
			Description: "京东自营，次日达",
		},
		{
			ID:          "jd_002",
			Name:        productName + " - 第三方店铺",
			Price:       2899.00,
			Platform:    "京东",
			URL:         "https://item.jd.com/002.html",
			Image:       "https://img.jd.com/sample2.jpg",
			Shop:        "授权专卖店",
			Sales:       5000,
			Description: "官方授权，正品保障",
		},
	}
	
	return append(products, mockData...)
}

func SearchPDD(productName string) []models.Product {
	products := []models.Product{}
	
	mockData := []models.Product{
		{
			ID:          "pdd_001",
			Name:        productName + " - 拼多多百亿补贴",
			Price:       2599.00,
			Platform:    "拼多多",
			URL:         "https://mobile.yangkeduo.com/goods.html?goods_id=001",
			Image:       "https://img.pddpic.com/sample.jpg",
			Shop:        "百亿补贴官方店",
			Sales:       50000,
			Description: "百亿补贴，全网最低",
		},
		{
			ID:          "pdd_002",
			Name:        productName + " - 团购价",
			Price:       2699.00,
			Platform:    "拼多多",
			URL:         "https://mobile.yangkeduo.com/goods.html?goods_id=002",
			Image:       "https://img.pddpic.com/sample2.jpg",
			Shop:        "品牌特卖店",
			Sales:       30000,
			Description: "团购优惠，买得越多省得越多",
		},
	}
	
	return append(products, mockData...)
}

func CleanAndDeduplicate(products []models.Product) []models.Product {
	seen := make(map[string]bool)
	result := []models.Product{}
	
	for _, product := range products {
		key := fmt.Sprintf("%s_%s_%.2f", product.Platform, product.Name, product.Price)
		if !seen[key] {
			seen[key] = true
			result = append(result, product)
		}
	}
	
	return result
}

func callRealAPI(apiURL string, params map[string]string) ([]byte, error) {
	u, err := url.Parse(apiURL)
	if err != nil {
		return nil, err
	}
	
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	
	resp, err := client.Get(u.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	return io.ReadAll(resp.Body)
}

func parseAPIResponse(data []byte, platform string) []models.Product {
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return []models.Product{}
	}
	
	products := []models.Product{}
	
	return products
}