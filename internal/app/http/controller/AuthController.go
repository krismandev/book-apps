package controller

import (
	"net/http"

	"book-apps/internal/domain"
	"book-apps/internal/usecase"
	"book-apps/utils"

	"github.com/labstack/echo/v4"
)

type AuthController struct {
	authUsecase *usecase.AuthUsecase
}

func NewAuthController(authUsecase *usecase.AuthUsecase) *AuthController {
	return &AuthController{
		authUsecase: authUsecase,
	}
}

func (c *AuthController) Register(ctx echo.Context) error {
	var req domain.RegisterRequest
	if err := ctx.Bind(&req); err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body", nil)
	}

	if err := ctx.Validate(req); err != nil {
		return utils.HandleError(ctx, err)
	}

	user, err := c.authUsecase.Register(ctx.Request().Context(), req)
	if err != nil {
		return utils.HandleError(ctx, err)
	}

	return utils.SuccessResponse(ctx, http.StatusCreated, "User registered successfully", map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}

func (c *AuthController) Login(ctx echo.Context) error {
	var req domain.LoginRequest
	if err := ctx.Bind(&req); err != nil {
		return utils.ErrorResponse(ctx, http.StatusBadRequest, "Invalid request body", nil)
	}

	if err := ctx.Validate(req); err != nil {
		return utils.HandleError(ctx, err)
	}

	token, err := c.authUsecase.Login(ctx.Request().Context(), req)
	if err != nil {
		return utils.HandleError(ctx, err)
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Login successful", token)
}

func (c *AuthController) GetProfile(ctx echo.Context) error {
	userID := ctx.Get("user_id").(uint)

	user, err := c.authUsecase.GetUserByID(ctx.Request().Context(), userID)
	if err != nil {
		return utils.HandleError(ctx, err)
	}

	return utils.SuccessResponse(ctx, http.StatusOK, "Profile retrieved successfully", map[string]interface{}{
		"id":       user.ID,
		"username": user.Username,
		"email":    user.Email,
	})
}
