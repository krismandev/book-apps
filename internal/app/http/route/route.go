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
	// Apply global middleware
	r.Echo.Use(middleware.RecoverMiddleware)
	r.Echo.Use(middleware.LoggerMiddleware)

	// Public routes (no auth required)
	r.InitPublicRoute()

	// Protected routes (auth required)
	r.InitProtectedRoute()
}

func (r *Route) InitPublicRoute() {
	// Health check
	r.Echo.GET("/ping", r.PingController.Ping)

	// Echo endpoint
	r.Echo.POST("/echo", r.EchoController.Echo)

	// Auth routes
	auth := r.Echo.Group("/auth")
	auth.POST("/token", r.AuthController.Login)
	auth.POST("/register", r.AuthController.Register)

	// Public book access (read only, without auth)
	r.Echo.GET("/books", r.BookController.GetAllBooks)
	r.Echo.GET("/books/:id", r.BookController.GetBook)
}

func (r *Route) InitProtectedRoute() {
	// Protected routes with JWT auth
	protected := r.Echo.Group("")
	protected.Use(r.AuthMiddleware.JWTAuth)

	// Auth profile
	protected.GET("/auth/profile", r.AuthController.GetProfile)

	// Protected book operations (create, update, delete)
	protected.POST("/books", r.BookController.CreateBook)
	protected.PUT("/books/:id", r.BookController.UpdateBook)
	protected.DELETE("/books/:id", r.BookController.DeleteBook)
}
