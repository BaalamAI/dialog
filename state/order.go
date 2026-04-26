package state

import (
	"encoding/json"
	"fmt"
)

// OrderItem represents a single product in a user's order, as captured
// by the LLM and stored in session state under [KeyOrder].
type OrderItem struct {
	ProductName string `json:"product_name"`
	Quantity    string `json:"quantity"`
	UnitPrice   string `json:"unit_price"`
}

// ParseOrderItems coerces the raw state value ([]any from JSON) into a
// typed []OrderItem slice. Returns nil if conversion fails.
func ParseOrderItems(raw any) []OrderItem {
	if raw == nil {
		return nil
	}
	if items, ok := raw.([]OrderItem); ok {
		return items
	}
	// Direct path for the common Redis case: []any of map[string]any.
	if arr, ok := raw.([]any); ok {
		result := make([]OrderItem, 0, len(arr))
		for _, v := range arr {
			if m, ok := v.(map[string]any); ok {
				result = append(result, OrderItem{
					ProductName: anyStr(m["product_name"]),
					Quantity:    anyStr(m["quantity"]),
					UnitPrice:   anyStr(m["unit_price"]),
				})
			}
		}
		return result
	}
	// Fallback: JSON round-trip for other representations.
	b, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	var items []OrderItem
	if err := json.Unmarshal(b, &items); err != nil {
		return nil
	}
	return items
}

func anyStr(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}
