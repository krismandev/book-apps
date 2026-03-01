package controller

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type EchoController struct{}

func NewEchoController() *EchoController {
	return &EchoController{}
}

type EchoRequest struct {
	Message string `json:"message"`
}

type EchoResponse struct {
	Echo string `json:"echo"`
}

func (c *EchoController) Echo(ctx echo.Context) error {
	var req EchoRequest
	if err := ctx.Bind(&req); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request body",
		})
	}

	return ctx.JSON(http.StatusOK, EchoResponse{
		Echo: req.Message,
	})
}
