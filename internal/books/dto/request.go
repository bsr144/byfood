package dto

type CreateBookRequest struct {
	Title       string  `json:"title" validate:"required,min=1,max=255"`
	Author      string  `json:"author" validate:"required,min=1,max=255"`
	Year        int     `json:"year" validate:"required,min=0,max=2025"`
	ISBN        *string `json:"isbn,omitempty" validate:"omitempty,isbn"`
	Genre       *string `json:"genre,omitempty" validate:"omitempty,max=60"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=2000"`
	CoverURL    *string `json:"cover_url,omitempty" validate:"omitempty,url"`
}

type UpdateBookRequest struct {
	Title       string  `json:"title" validate:"required,min=1,max=255"`
	Author      string  `json:"author" validate:"required,min=1,max=255"`
	Year        int     `json:"year" validate:"required,min=0,max=2025"`
	ISBN        *string `json:"isbn,omitempty" validate:"omitempty,isbn"`
	Genre       *string `json:"genre,omitempty" validate:"omitempty,max=60"`
	Description *string `json:"description,omitempty" validate:"omitempty,max=2000"`
	CoverURL    *string `json:"cover_url,omitempty" validate:"omitempty,url"`
}

type ListBooksRequest struct {
	Query    string `query:"q"`
	Page     int    `query:"page" validate:"min=1"`
	PageSize int    `query:"page_size" validate:"min=1,max=100"`
	Sort     string `query:"sort"`
}
