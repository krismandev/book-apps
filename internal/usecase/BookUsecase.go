package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"book-apps/infrastructure/cache"
	"book-apps/internal/domain"
	"book-apps/utils"

	"github.com/google/uuid"
)

type BookUsecase struct {
	bookRepo domain.BookRepository
	redis    *cache.RedisConnection
}

func NewBookUsecase(bookRepo domain.BookRepository, redis *cache.RedisConnection) *BookUsecase {
	return &BookUsecase{
		bookRepo: bookRepo,
		redis:    redis,
	}
}

func (u *BookUsecase) CreateBook(ctx context.Context, req domain.CreateBookRequest) (*domain.BookResponse, error) {

	bookId := uuid.New().String()
	book := &domain.Book{
		ID:     bookId,
		Title:  req.Title,
		Author: req.Author,
		Year:   req.Year,
	}

	if err := u.bookRepo.Create(book); err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to create book"}
	}

	u.redis.DeleteByPattern(ctx, "books:*")

	response := domain.ToBookResponse(book)
	return &response, nil
}

func (u *BookUsecase) GetBookByID(ctx context.Context, id string) (*domain.BookResponse, error) {

	cacheKey := fmt.Sprintf("book:%s", id)
	if u.redis != nil {
		cached, err := u.redis.Get(ctx, cacheKey)
		if err == nil && cached != "" {
			var book domain.Book
			if json.Unmarshal([]byte(cached), &book) == nil {
				response := domain.ToBookResponse(&book)
				return &response, nil
			}
		}
	}

	book, err := u.bookRepo.FindByID(id)
	if err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to fetch book"}
	}
	if book == nil {
		return nil, &utils.NotFoundError{Message: "Book not found"}
	}

	if u.redis != nil {
		if data, err := json.Marshal(book); err == nil {
			u.redis.Set(ctx, cacheKey, string(data), 5*time.Minute)
		}
	}

	response := domain.ToBookResponse(book)
	return &response, nil
}

func (u *BookUsecase) GetAllBooks(ctx context.Context, filter domain.BookFilter) (*domain.BookListResponse, error) {

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	// Try cache for unfiltered requests
	cacheKey := fmt.Sprintf("books:page:%d:limit:%d:author:%s:title:%s", filter.Page, filter.Limit, filter.Author, filter.Title)
	if u.redis != nil {
		cached, err := u.redis.Get(ctx, cacheKey)
		if err == nil && cached != "" {
			var response domain.BookListResponse
			if json.Unmarshal([]byte(cached), &response) == nil {
				return &response, nil
			}
		}
	}

	books, total, err := u.bookRepo.FindAll(filter)
	if err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to fetch books"}
	}

	response := domain.ToBookListResponse(books, filter.Page, filter.Limit, total)

	if u.redis != nil {
		if data, err := json.Marshal(response); err == nil {
			u.redis.Set(ctx, cacheKey, string(data), 2*time.Minute)
		}
	}

	return &response, nil
}

func (u *BookUsecase) UpdateBook(ctx context.Context, id string, req domain.UpdateBookRequest) (*domain.BookResponse, error) {
	book, err := u.bookRepo.FindByID(id)
	if err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to fetch book"}
	}
	if book == nil {
		return nil, &utils.NotFoundError{Message: "Book not found"}
	}

	if req.Title != nil {
		book.Title = *req.Title
	}
	if req.Author != nil {
		book.Author = *req.Author
	}
	if req.Year != nil {
		book.Year = *req.Year
	}

	if err := u.bookRepo.Update(book); err != nil {
		return nil, &utils.InternalServerError{Message: "Failed to update book"}
	}

	u.invalidateBookCache(ctx, id)
	u.redis.DeleteByPattern(ctx, "books:*")

	response := domain.ToBookResponse(book)
	return &response, nil
}

func (u *BookUsecase) DeleteBook(ctx context.Context, id string) error {
	book, err := u.bookRepo.FindByID(id)
	if err != nil {
		return &utils.InternalServerError{Message: "Failed to fetch book"}
	}
	if book == nil {
		return &utils.NotFoundError{Message: "Book not found"}
	}

	if err := u.bookRepo.Delete(id); err != nil {
		return &utils.InternalServerError{Message: "Failed to delete book"}
	}

	u.invalidateBookCache(ctx, id)
	u.redis.DeleteByPattern(ctx, "books:*")

	return nil
}

func (u *BookUsecase) invalidateBookCache(ctx context.Context, id string) {
	if u.redis != nil {
		cacheKey := fmt.Sprintf("book:%s", id)
		u.redis.Delete(ctx, cacheKey)
	}
}
