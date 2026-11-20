package api

// Envelope adalah bentuk response sukses yang dipakai semua endpoint.
type Envelope[T any] struct {
	Data T     `json:"data"`
	Meta *Meta `json:"meta,omitempty"`
}

type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

func NewMeta(total int64, page, limit int) *Meta {
	if limit <= 0 {
		limit = 25
	}
	totalPages := total / int64(limit)
	if total%int64(limit) != 0 {
		totalPages++
	}
	return &Meta{Page: page, Limit: limit, Total: total, TotalPages: totalPages}
}

// PageInput dipakai ulang di semua endpoint list.
type PageInput struct {
	Page  int `query:"page" default:"1" minimum:"1"`
	Limit int `query:"limit" default:"25" minimum:"1" maximum:"100"`
}

func (p PageInput) Offset() int { return (p.Page - 1) * p.Limit }
