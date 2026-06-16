package models

type PaginationRequest struct {
	Page     int `query:"page"`
	PageSize int `query:"page_size"`
}

type PaginationParams struct {
	Limit  int32
	Offset int32
}

type Pagination struct {
	CurrentPage int         `json:"current_page"`
	TotalPages  int         `json:"total_pages"`
	TotalItems  int64       `json:"total_items"`
	Data        interface{} `json:"data"`
}
