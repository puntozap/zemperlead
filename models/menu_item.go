package models

import "time"

// MenuItem is one entry of a tenant's sidebar. An item with no URL is a group
// that opens to show its children.
type MenuItem struct {
	ID        int64     `json:"id"`
	ParentID  *int64    `json:"parent_id"`
	Label     string    `json:"label"`
	Icon      string    `json:"icon"`
	Color     string    `json:"color"`
	URL       *string   `json:"url"`
	Resource  *string   `json:"resource"`
	SortOrder int       `json:"sort_order"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
