package domain

import (
	"time"
)

type Book struct {
	ID        string     `gorm:"primaryKey" json:"id"` // uuid
	Title     string     `gorm:"not null" json:"title"`
	Author    string     `gorm:"not null" json:"author"`
	Year      int        `json:"year"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

func (Book) TableName() string {
	return "books"
}

type CreateBookRequest struct {
	Title  string `json:"title" validate:"required,min=1,max=255"`
	Author string `json:"author" validate:"required,min=1,max=255"`
	Year   int    `json:"year" validate:"required,min=1000,max=9999"`
}

type UpdateBookRequest struct {
	Title  *string `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
	Author *string `json:"author,omitempty" validate:"omitempty,min=1,max=255"`
	Year   *int    `json:"year,omitempty" validate:"omitempty,min=1000,max=9999"`
}

type BookResponse struct {
	ID        string    `json:"id"` // uuid
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Year      int       `json:"year"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type BookListResponse struct {
	Data       []BookResponse `json:"data"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalItems int64          `json:"total_items"`
	TotalPages int            `json:"total_pages"`
}

type BookFilter struct {
	Author string
	Title  string
	Page   int
	Limit  int
}

type BookRepository interface {
	Create(book *Book) error
	FindByID(id string) (*Book, error)
	FindAll(filter BookFilter) ([]Book, int64, error)
	Update(book *Book) error
	Delete(id string) error
	FindByISBN(isbn string) (*Book, error)
}

func ToBookResponse(book *Book) BookResponse {
	return BookResponse{
		ID:        book.ID,
		Title:     book.Title,
		Author:    book.Author,
		Year:      book.Year,
		CreatedAt: book.CreatedAt,
		UpdatedAt: book.UpdatedAt,
	}
}

func ToBookListResponse(books []Book, page, limit int, total int64) BookListResponse {
	var responses []BookResponse
	for _, book := range books {
		responses = append(responses, ToBookResponse(&book))
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return BookListResponse{
		Data:       responses,
		Page:       page,
		Limit:      limit,
		TotalItems: total,
		TotalPages: totalPages,
	}
}
