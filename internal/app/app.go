package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"book-apps/infrastructure/cache"
	"book-apps/infrastructure/database"
	"book-apps/internal/app/http/controller"
	"book-apps/internal/app/http/middleware"
	"book-apps/internal/app/http/route"
	"book-apps/internal/config"
	"book-apps/internal/domain"
	"book-apps/internal/repository"
	"book-apps/internal/usecase"
	"book-apps/utils"

	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/sirupsen/logrus"
)

type Application struct {
	Config *config.Config
	DB     *database.DBConnection
	Redis  *cache.RedisConnection
	Echo   *echo.Echo
}

func NewApplication(cfg *config.Config, db *database.DBConnection, redis *cache.RedisConnection) *Application {
	e := echo.New()
	e.HideBanner = true
	e.Validator = utils.NewCustomValidator()

	// Add CORS middleware
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	return &Application{
		Config: cfg,
		DB:     db,
		Redis:  redis,
		Echo:   e,
	}
}

func (app *Application) Run() {
	var wg sync.WaitGroup

	// Auto-migrate database
	app.migrateDB()

	// Initialize repositories
	bookRepo := repository.NewBookRepository(app.DB)
	userRepo := repository.NewUserRepository(app.DB)

	// Initialize usecases
	bookUsecase := usecase.NewBookUsecase(bookRepo, app.Redis)
	authUsecase := usecase.NewAuthUsecase(userRepo, app.Redis, app.Config)

	// Initialize controllers
	pingController := controller.NewPingController()
	echoController := controller.NewEchoController()
	bookController := controller.NewBookController(bookUsecase)
	authController := controller.NewAuthController(authUsecase)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authUsecase)

	// Setup routes
	routeConfig := route.Route{
		Echo:           app.Echo,
		PingController: pingController,
		EchoController: echoController,
		BookController: bookController,
		AuthController: authController,
		AuthMiddleware: authMiddleware,
	}
	routeConfig.InitRoute()

	// Setup graceful shutdown
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Start HTTP server
	wg.Add(1)
	go func() {
		defer wg.Done()
		addr := fmt.Sprintf("%s:%s", app.Config.Host, app.Config.Port)
		logrus.Infof("Starting server on %s", addr)
		if err := app.Echo.Start(addr); err != nil && err != http.ErrServerClosed {
			logrus.Errorf("HTTP server error: %v", err)
			stop()
		}
	}()

	// Wait for shutdown signal
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := app.Echo.Shutdown(shutdownCtx); err != nil {
			logrus.Errorf("Error during shutdown: %v", err)
		}
	}()

	<-ctx.Done()
	logrus.Info("Shutdown signal received")
	wg.Wait()
	logrus.Info("Application stopped")
}

func (app *Application) migrateDB() {
	logrus.Info("Running database migrations...")
	if err := app.DB.DB.AutoMigrate(&domain.Book{}, &domain.User{}); err != nil {
		logrus.Fatalf("Failed to migrate database: %v", err)
	}
	logrus.Info("Database migrations completed")
}
