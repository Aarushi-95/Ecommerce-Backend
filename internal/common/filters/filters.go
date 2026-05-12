package filters

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ecommerce/backend/internal/common/types"
)

// Strategy interface

// FilterStrategy builds a SQL fragment for a single filter.
type FilterStrategy interface {
	GenerateQuery(filter types.FilterType) (*string, error)
}

// Factory

// FilterFactory selects the correct FilterStrategy based on filter.Type.
type FilterFactory struct{}

func (f FilterFactory) GenerateStrategy(filter types.FilterType) (FilterStrategy, error) {
	switch filter.Type {
	case "is":
		return &IsFilter{}, nil
	case "isNot":
		return &IsNotFilter{}, nil
	case "includes":
		return &IncludesFilter{}, nil
	case "doesNotInclude":
		return &DoesNotIncludeFilter{}, nil
	case "isBefore":
		return &IsBeforeFilter{}, nil
	case "isAfter":
		return &IsAfterFilter{}, nil
	case "greaterThan":
		return &GreaterThanFilter{}, nil
	case "lessThan":
		return &LessThanFilter{}, nil
	case "isNull":
		return &IsNullFilter{}, nil
	case "isNotNull":
		return &IsNotNullFilter{}, nil
	case "contains":
		return &ContainsFilter{}, nil
	default:
		return nil, fmt.Errorf("unsupported filter type: %s", filter.Type)
	}
}

type FilterContext struct{}

func (c *FilterContext) ApplyFilters(filters []types.FilterType) (*string, error) {
	if len(filters) == 0 {
		empty := ""
		return &empty, nil
	}
	grouped := c.groupIsFilters(filters)

	var parts []string
	for _, f := range grouped {
		strategy, err := FilterFactory{}.GenerateStrategy(f)
		if err != nil {
			return nil, fmt.Errorf("filter strategy error for %+v: %w", f, err)
		}
		q, err := strategy.GenerateQuery(f)
		if err != nil {
			return nil, fmt.Errorf("filter query error for %+v: %w", f, err)
		}
		if q != nil && *q != "" {
			parts = append(parts, *q)
		}
	}

	result := strings.Join(parts, " AND ")
	return &result, nil
}

// groupIsFilters merges multiple IS / IS-NOT filters on the same field into one.
func (c *FilterContext) groupIsFilters(filters []types.FilterType) []types.FilterType {
	grouped := make(map[string]types.FilterType)
	var order []string

	for _, f := range filters {
		key := f.Type + ":" + f.Field
		if f.Type == "is" || f.Type == "isNot" {
			if existing, ok := grouped[key]; ok {
				ev, _ := toSlice(existing.Value)
				nv, _ := toSlice(f.Value)
				merged := intersect(ev, nv)
				existing.Value = merged
				grouped[key] = existing
			} else {
				grouped[key] = f
				order = append(order, key)
			}
		} else {
			grouped[key] = f
			order = append(order, key)
		}
	}

	result := make([]types.FilterType, 0, len(order))
	for _, k := range order {
		result = append(result, grouped[k])
	}
	return result
}

// ParseFilter — converts raw query-param structs to []types.FilterType

// ParseFilter marshals any filter-struct slice into the canonical FilterType slice.
func ParseFilter[T any](raw *[]T) []types.FilterType {
	if raw == nil {
		return nil
	}
	result := make([]types.FilterType, 0, len(*raw))
	for _, item := range *raw {
		b, err := json.Marshal(item)
		if err != nil {
			continue
		}
		var ft types.FilterType
		if err := json.Unmarshal(b, &ft); err != nil {
			continue
		}
		result = append(result, ft)
	}
	return result
}

// helpers

func toSlice(v interface{}) ([]interface{}, bool) {
	if s, ok := v.([]interface{}); ok {
		return s, true
	}
	return []interface{}{v}, false
}

func intersect(a, b []interface{}) []interface{} {
	set := make(map[interface{}]struct{}, len(a))
	for _, x := range a {
		set[x] = struct{}{}
	}
	var out []interface{}
	for _, x := range b {
		if _, ok := set[x]; ok {
			out = append(out, x)
		}
	}
	return out
}

// qualifyColumn turns "products.name" into "products_name" where needed.
func qualifyColumn(col string) string {
	// preserve table.column as-is for SQL; just return as given
	return col
}

// Concrete strategies

type IsFilter struct{}

func (f *IsFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	vals, _ := toSlice(filter.Value)
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s IN (%s)", col, placeholders(vals))
	return &q, nil
}

type IsNotFilter struct{}

func (f *IsNotFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	vals, _ := toSlice(filter.Value)
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s NOT IN (%s)", col, placeholders(vals))
	return &q, nil
}

type IncludesFilter struct{}

func (f *IncludesFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s LIKE '%%%v%%'", col, filter.Value)
	return &q, nil
}

type DoesNotIncludeFilter struct{}

func (f *DoesNotIncludeFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s NOT LIKE '%%%v%%'", col, filter.Value)
	return &q, nil
}

type ContainsFilter struct{}

func (f *ContainsFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("LOWER(%s) LIKE LOWER('%%%v%%')", col, filter.Value)
	return &q, nil
}

type IsBeforeFilter struct{}

func (f *IsBeforeFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s < '%v'", col, filter.Value)
	return &q, nil
}

type IsAfterFilter struct{}

func (f *IsAfterFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s > '%v'", col, filter.Value)
	return &q, nil
}

type GreaterThanFilter struct{}

func (f *GreaterThanFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s > %v", col, filter.Value)
	return &q, nil
}

type LessThanFilter struct{}

func (f *LessThanFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s < %v", col, filter.Value)
	return &q, nil
}

type IsNullFilter struct{}

func (f *IsNullFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s IS NULL", col)
	return &q, nil
}

type IsNotNullFilter struct{}

func (f *IsNotNullFilter) GenerateQuery(filter types.FilterType) (*string, error) {
	col := qualifyColumn(filter.Field)
	q := fmt.Sprintf("%s IS NOT NULL", col)
	return &q, nil
}

// placeholders formats a []interface{} into SQL value literals.
func placeholders(vals []interface{}) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		switch vt := v.(type) {
		case string:
			parts[i] = fmt.Sprintf("'%s'", vt)
		default:
			parts[i] = fmt.Sprintf("%v", v)
		}
	}
	return strings.Join(parts, ", ")
}
