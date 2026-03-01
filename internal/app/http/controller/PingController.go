package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type PingController struct{}

func NewPingController() *PingController {
	return &PingController{}
}

func (c *PingController) Ping(ctx echo.Context) error {
	return ctx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
	})
}
