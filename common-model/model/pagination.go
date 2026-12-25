package model

type Page[T any] struct {
	Data       []T   `json:"data"`
	PageNumber int32 `json:"page_number"`
	TotalPages int32 `json:"total_pages"`
}

// OfPage - a page constructor
func OfPage[T any](data []T, pageNumber int32, totalPages int32) Page[T] {
	return Page[T]{
		Data:       data,
		PageNumber: pageNumber,
		TotalPages: totalPages,
	}
}
