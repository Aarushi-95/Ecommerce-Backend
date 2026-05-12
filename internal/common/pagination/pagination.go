package pagination

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/ecommerce/backend/internal/common/types"
)

const (
	DefaultPageSize = 10
	MinPageSize     = 2
	MaxPageSize     = 100
)

// ParsePagination validates and parses pagination query parameters.
func ParsePagination(pageToken *string, pageSize *int) (*[]int64, *int, error) {
	if pageToken != nil && pageSize != nil {
		return nil, nil, fmt.Errorf("pageToken and pageSize cannot be provided simultaneously")
	}

	if pageSize != nil {
		if *pageSize < MinPageSize || *pageSize > MaxPageSize {
			return nil, nil, fmt.Errorf("pageSize must be between %d and %d", MinPageSize, MaxPageSize)
		}
		if *pageSize%MinPageSize != 0 {
			return nil, nil, fmt.Errorf("pageSize must be a multiple of %d", MinPageSize)
		}
	}

	parsedToken := new([]int64)
	if pageToken != nil {
		raw, err := base64.StdEncoding.DecodeString(*pageToken)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid pageToken encoding")
		}
		if err := json.Unmarshal(raw, parsedToken); err != nil {
			return nil, nil, fmt.Errorf("invalid pageToken format")
		}
	}

	effective := DefaultPageSize
	if pageSize != nil {
		effective = *pageSize
	}

	return parsedToken, &effective, nil
}

// ToPageTokens converts pages (slices of ID arrays) into base64-encoded strings
// that the client can pass back as the next pageToken.
func ToPageTokens(pages [][]int64) []string {
	tokens := make([]string, 0, len(pages))
	for _, page := range pages {
		raw, _ := json.Marshal(page)
		tokens = append(tokens, base64.StdEncoding.EncodeToString(raw))
	}
	return tokens
}

// BuildResponse constructs a standard paginated response structure.
type PagedResult[T any] struct {
	Data       []T              `json:"data"`
	Pagination PaginationResult `json:"pagination"`
}

// PaginationResult is the pagination metadata returned to clients.
type PaginationResult struct {
	PageSize         int      `json:"page_size"`
	PageTokens       []string `json:"page_tokens"`
	TotalCountApprox int      `json:"total_count_approx"`
}

// BuildPagedResult assembles the final response from raw pagination info.
func BuildPagedResult[T any](data []T, info types.PaginationInfo, pageSize int) PagedResult[T] {
	return PagedResult[T]{
		Data: data,
		Pagination: PaginationResult{
			PageSize:         pageSize,
			PageTokens:       ToPageTokens(info.Pages),
			TotalCountApprox: info.TotalCountApprox,
		},
	}
}
