package route

import (
	"book-apps/internal/app/http/controller"
	"book-apps/internal/app/http/middleware"

	"github.com/labstack/echo/v4"
)

type Route struct {
	Echo           *echo.Echo
	PingController *controller.PingController
	EchoController *controller.EchoController
	BookController *controller.BookController
	AuthController *controller.AuthController
	AuthMiddleware *middleware.AuthMiddleware
}

func (r *Route) InitRoute() {

	r.Echo.Use(middleware.RecoverMiddleware)
	r.Echo.Use(middleware.LoggerMiddleware)

	r.InitPublicRoute()

	r.InitProtectedRoute()
}

func (r *Route) InitPublicRoute() {
	r.Echo.GET("/ping", r.PingController.Ping)

	r.Echo.POST("/echo", r.EchoController.Echo)

	auth := r.Echo.Group("/auth")
	auth.POST("/token", r.AuthController.Login)
	auth.POST("/register", r.AuthController.Register)

}

func (r *Route) InitProtectedRoute() {
	protected := r.Echo.Group("")
	protected.Use(r.AuthMiddleware.JWTAuth)

	protected.GET("/auth/profile", r.AuthController.GetProfile)

	protected.POST("/books", r.BookController.CreateBook)
	protected.GET("/books", r.BookController.GetAllBooks)
	protected.GET("/books/:id", r.BookController.GetBook)
	protected.PUT("/books/:id", r.BookController.UpdateBook)
	protected.DELETE("/books/:id", r.BookController.DeleteBook)
}
