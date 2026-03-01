package utils

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   interface{} `json:"error,omitempty"`
}

func SuccessResponse(c echo.Context, statusCode int, message string, data interface{}) error {
	return c.JSON(statusCode, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func ErrorResponse(c echo.Context, statusCode int, message string, err interface{}) error {
	return c.JSON(statusCode, Response{
		Success: false,
		Message: message,
		Error:   err,
	})
}

func HandleError(c echo.Context, err error) error {
	// Log the error with context
	logrus.WithFields(logrus.Fields{
		"method": c.Request().Method,
		"path":   c.Request().URL.Path,
		"error":  err.Error(),
	}).Error("Request error")

	switch e := err.(type) {
	case *BadRequestError:
		return ErrorResponse(c, http.StatusBadRequest, e.Message, nil)
	case *UnauthorizedError:
		return ErrorResponse(c, http.StatusUnauthorized, e.Message, nil)
	case *ForbiddenError:
		return ErrorResponse(c, http.StatusForbidden, e.Message, nil)
	case *NotFoundError:
		return ErrorResponse(c, http.StatusNotFound, e.Message, nil)
	case *ConflictError:
		return ErrorResponse(c, http.StatusConflict, e.Message, nil)
	case *UnprocessableError:
		return ErrorResponse(c, http.StatusUnprocessableEntity, e.Message, nil)
	case *ValidationErrors:
		return ErrorResponse(c, http.StatusBadRequest, "Validation failed", e.Errors)
	case *InternalServerError:
		logrus.WithField("error", err.Error()).Error("Internal server error")
		return ErrorResponse(c, http.StatusInternalServerError, e.Message, nil)
	default:
		logrus.WithField("error", err.Error()).Error("Unhandled error")
		return ErrorResponse(c, http.StatusInternalServerError, "Internal server error", nil)
	}
}
