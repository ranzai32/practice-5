package domain

import "time"

type User struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	Gender    string     `json:"gender"`
	BirthDate time.Time  `json:"birth_date"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

type PaginatedResponse struct {
	Data       []User `json:"data"`
	TotalCount int    `json:"total_count"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

type CursorPaginatedResponse struct {
	Data       []User `json:"data"`
	NextCursor *int   `json:"next_cursor"`
}

type UserFilter struct {
	ID        *int
	Name      *string
	Email     *string
	Gender    *string
	BirthDate *time.Time
	Status    *string
}

type PaginationParams struct {
	Page     int
	PageSize int
	OrderBy  string
}

type CursorParams struct {
	Cursor   *int
	PageSize int
}
