package model

// PageResponse represents a paginated response.
type PageResponse[E any] struct {
	Items      []E `json:"items"`
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}
