package controller

import (
	"net/http"
	"strconv"

	"book-apps/internal/domain"
	"book-apps/internal/usecase"
	"book-apps/utils"

	"github.com/labstack/echo/v4"
)

type BookController struct {
	bookUsecase *usecase.BookUsecase
}

func NewBookController(bookUsecase *usecase.BookUsecase) *BookController {
	return &BookController{
		bookUsecase: bookUsecase,
	}
}

func (c *BookController) CreateBook(ctx echo.Context) error {
	var req domain.CreateBookRequest
	if err := ctx.Bind(&req); err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body", nil)
	}

	if err := ctx.Validate(req); err != nil {
		return utils.HandleError(ctx, err)
	}

	book, err := c.bookUsecase.CreateBook(ctx.Request().Context(), req)
	if err != nil {
		return utils.HandleError(ctx, err)
	}

	return utils.SuccessResponse(ctx, http.StatusCreated, "Book created successfully", book)
}

func (c *BookController) GetBook(ctx echo.Context) error {
	idParam := ctx.Param("id")
	book, err := c.bookUsecase.GetBookByID(ctx.Request().Context(), idParam)
	if err != nil {
		return utils.HandleError(ctx, err)
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Book retrieved successfully", book)
}

func (c *BookController) GetAllBooks(ctx echo.Context) error {
	author := ctx.QueryParam("author")
	title := ctx.QueryParam("title")

	page, _ := strconv.Atoi(ctx.QueryParam("page"))
	if page < 1 {
		page = 1
	}

	limit, _ := strconv.Atoi(ctx.QueryParam("limit"))
	if limit < 1 {
		limit = 10
	}

	filter := domain.BookFilter{
		Author: author,
		Title:  title,
		Page:   page,
		Limit:  limit,
	}

	books, err := c.bookUsecase.GetAllBooks(ctx.Request().Context(), filter)
	if err != nil {
		return utils.HandleError(ctx, err)
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Books retrieved successfully", books)
}

func (c *BookController) UpdateBook(ctx echo.Context) error {
	idParam := ctx.Param("id")

	var req domain.UpdateBookRequest
	if err := ctx.Bind(&req); err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body", nil)
	}

	if err := ctx.Validate(req); err != nil {
		return utils.HandleError(ctx, err)
	}

	book, err := c.bookUsecase.UpdateBook(ctx.Request().Context(), idParam, req)
	if err != nil {
		return utils.HandleError(ctx, err)
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Book updated successfully", book)
}

func (c *BookController) DeleteBook(ctx echo.Context) error {
	idParam := ctx.Param("id")

	if err := c.bookUsecase.DeleteBook(ctx.Request().Context(), idParam); err != nil {
		return utils.HandleError(ctx, err)
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Book deleted successfully", nil)
}
