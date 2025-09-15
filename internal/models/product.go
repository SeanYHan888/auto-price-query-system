package models

type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Platform    string  `json:"platform"`
	URL         string  `json:"url"`
	Image       string  `json:"image"`
	Shop        string  `json:"shop"`
	Sales       int     `json:"sales"`
	Description string  `json:"description"`
}

type SearchRequest struct {
	ProductName string   `json:"productName" binding:"required"`
	Keywords    []string `json:"keywords"`
	UseAI       bool     `json:"useAI"`
}

type SearchResponse struct {
	Success      bool      `json:"success"`
	Message      string    `json:"message"`
	Products     []Product `json:"products"`
	RawFile      string    `json:"rawFile,omitempty"`
	FilteredFile string    `json:"filteredFile,omitempty"`
}