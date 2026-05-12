package sorting

import (
	"fmt"
	"strings"

	"github.com/ecommerce/backend/internal/common/types"
)

// AllowedOrders are the only accepted direction strings.
var AllowedOrders = map[string]bool{"ASC": true, "DESC": true}

// ParseSortBy parses raw query parameters into a types.SortBy value.
// sortField and sortOrder come directly from the HTTP query string.
func ParseSortBy(sortField, sortOrder *string) types.SortBy {
	if sortField == nil {
		return types.SortBy{Field: "created_at", Order: "DESC"}
	}
	order := "ASC"
	if sortOrder != nil {
		upper := strings.ToUpper(*sortOrder)
		if AllowedOrders[upper] {
			order = upper
		}
	}
	return types.SortBy{Field: *sortField, Order: order}
}

// ToOrderClause converts a SortBy into a raw SQL ORDER BY fragment.
func ToOrderClause(s types.SortBy) string {
	if s.Field == "" {
		return "created_at DESC"
	}
	order := s.Order
	if !AllowedOrders[strings.ToUpper(order)] {
		order = "ASC"
	}
	return fmt.Sprintf("%s %s", s.Field, strings.ToUpper(order))
}

// ValidateField ensures the requested sort field is in the allowed set.
// Pass the allowed fields for the resource to prevent SQL injection.
func ValidateField(field string, allowed []string) error {
	for _, a := range allowed {
		if a == field {
			return nil
		}
	}
	return fmt.Errorf("sort field '%s' is not allowed; valid fields: %v", field, allowed)
}
