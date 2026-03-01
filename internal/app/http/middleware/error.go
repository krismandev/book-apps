package middleware

import (
	"net/http"

	"book-apps/utils"

	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

func ErrorHandlerMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		err := next(c)
		if err != nil {
			logrus.WithError(err).Error("request error")

			// Check if it's an Echo HTTP error
			if he, ok := err.(*echo.HTTPError); ok {
				return c.JSON(he.Code, utils.Response{
					Success: false,
					Message: he.Message.(string),
				})
			}

			return utils.HandleError(c, err)
		}
		return nil
	}
}

func RecoverMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		defer func() {
			if r := recover(); r != nil {
				logrus.WithField("panic", r).Error("recovered from panic")
				c.JSON(http.StatusInternalServerError, utils.Response{
					Success: false,
					Message: "Internal server error",
				})
			}
		}()
		return next(c)
	}
}
