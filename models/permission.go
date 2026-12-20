package models

import "time"

// Permission is one cell row of the matrix: what a role may do with a resource.
type Permission struct {
	ID        int64     `json:"id"`
	RoleID    int64     `json:"role_id"`
	Resource  string    `json:"resource"`
	CanBrowse bool      `json:"can_browse"`
	CanRead   bool      `json:"can_read"`
	CanEdit   bool      `json:"can_edit"`
	CanAdd    bool      `json:"can_add"`
	CanDelete bool      `json:"can_delete"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
