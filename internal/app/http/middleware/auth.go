package middleware

import (
	"strings"

	"book-apps/internal/usecase"
	"book-apps/utils"

	"github.com/labstack/echo/v4"
)

type AuthMiddleware struct {
	authUsecase *usecase.AuthUsecase
}

func NewAuthMiddleware(authUsecase *usecase.AuthUsecase) *AuthMiddleware {
	return &AuthMiddleware{
		authUsecase: authUsecase,
	}
}

func (m *AuthMiddleware) JWTAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return utils.ErrorResponse(c, 401, "Missing authorization header", nil)
		}

		// Check Bearer token format
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return utils.ErrorResponse(c, 401, "Invalid authorization header format", nil)
		}

		tokenString := parts[1]

		claims, err := m.authUsecase.ValidateToken(tokenString)
		if err != nil {
			return utils.ErrorResponse(c, 401, "Invalid or expired token", nil)
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		return next(c)
	}
}

// OptionalJWTAuth is a middleware that validates JWT if present, but doesn't require it
func (m *AuthMiddleware) OptionalJWTAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			return next(c)
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return next(c)
		}

		tokenString := parts[1]

		claims, err := m.authUsecase.ValidateToken(tokenString)
		if err == nil {
			c.Set("user_id", claims.UserID)
			c.Set("username", claims.Username)
		}

		return next(c)
	}
}
