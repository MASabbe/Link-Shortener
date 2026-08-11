package domain

// PaginationMetadata represents the pagination details included in list responses.
type PaginationMetadata struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalCount int64 `json:"total_count"`
	TotalPages int   `json:"total_pages"`
}

// NewPaginationMetadata calculates total pages and sets up metadata.
func NewPaginationMetadata(page, perPage int, totalCount int64) PaginationMetadata {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	totalPages := int((totalCount + int64(perPage) - 1) / int64(perPage))
	if totalPages == 0 && totalCount > 0 {
		totalPages = 1
	}

	return PaginationMetadata{
		Page:       page,
		PerPage:    perPage,
		TotalCount: totalCount,
		TotalPages: totalPages,
	}
}
