package models

import "time"

// Columns is how many columns its forms have: two when it says so, else one.
func (t Tenant) Columns() int {
	if t.FormColumns == 2 {
		return 2
	}

	return 1
}

type Tenant struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Slug     string  `json:"slug"`
	Database string  `json:"-"`
	Active   bool    `json:"active"`
	Theme    *string `json:"-"`
	// FormColumns is how many columns the forms of its BREAD screens have: 1 or 2.
	FormColumns int `json:"form_columns" db:"form_columns"`
	// AIEnabled says the company has an assistant to chat with. Its settings,
	// including the key, are in AI: encrypted, and never sent to a browser.
	AIEnabled bool      `json:"-" db:"ai_enabled"`
	AI        *string   `json:"-" db:"ai"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
