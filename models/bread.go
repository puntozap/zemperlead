package models

import "time"

// Bread is the definition the superadmin makes of a table: how the table is
// listed, read, edited, added to and deleted from, by anyone whose role allows it.
type Bread struct {
	ID            int64   `json:"id"`
	TableName     string  `json:"table_name"`
	Slug          string  `json:"slug"`
	Singular      string  `json:"singular"`
	Plural        string  `json:"plural"`
	Icon          string  `json:"icon"`
	Color         string  `json:"color"`
	TitleColumn   *string `json:"title_column"`
	SortColumn    *string `json:"sort_column"`
	SortDesc      bool    `json:"sort_desc"`
	HasTimestamps bool    `json:"has_timestamps"`
	// What the side panel of the screen is made of; see package bread.
	DateColumn *string `json:"date_column"`
	Panel      *string `json:"panel"`
	Help       *string `json:"help"`
	// The model and the controller it is tied to, by the names they are registered under.
	Model      *string   `json:"model"`
	Controller *string   `json:"controller"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// BreadField is one column of a Bread's table, and what may be done with it.
type BreadField struct {
	ID            int64   `json:"id"`
	BreadID       int64   `json:"bread_id"`
	ColumnName    string  `json:"column_name"`
	Label         string  `json:"label"`
	Type          string  `json:"type"`
	InBrowse      bool    `json:"in_browse"`
	InRead        bool    `json:"in_read"`
	InEdit        bool    `json:"in_edit"`
	InAdd         bool    `json:"in_add"`
	Required      bool    `json:"required"`
	RelationTable *string `json:"relation_table"`
	RelationLabel *string `json:"relation_label"`
	// For the relations that are not a column: the column that points back to this
	// table (in the related table, or in the pivot), the pivot table, and the pivot
	// column that points to the related table.
	RelationKey      *string   `json:"relation_key"`
	RelationPivot    *string   `json:"relation_pivot"`
	RelationPivotKey *string   `json:"relation_pivot_key"`
	SortOrder        int       `json:"sort_order"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
