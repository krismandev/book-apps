package database

import (
	"sync"

	"book-apps/internal/config"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type DBConnection struct {
	DB *gorm.DB
}

var (
	instance *DBConnection
	once     sync.Once
)

func NewConnection(cfg *config.Config) (*DBConnection, error) {
	var err error
	once.Do(func() {
		db, dbErr := gorm.Open(sqlite.Open(cfg.DBPath), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		})
		if dbErr != nil {
			logrus.Fatalf("Failed to create db connection: %v", dbErr)
			err = dbErr
			return
		}

		db.Exec(`
			CREATE TABLE IF NOT EXISTS users (
				id TEXT PRIMARY KEY,
				username TEXT NOT NULL UNIQUE,
				password TEXT NOT NULL,
				email TEXT NOT NULL UNIQUE,
				created_at DATETIME DEFAULT NULL,
				updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				deleted_at DATETIME
			)
		`)

		db.Exec(`
			CREATE TABLE IF NOT EXISTS books (
				id TEXT PRIMARY KEY,
				title TEXT NOT NULL,
				author TEXT NOT NULL,
				year INTEGER,
				created_at DATETIME DEFAULT NULL,
				updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
				deleted_at DATETIME DEFAULT NULL
			)
		`)

		// Create indexes
		db.Exec(`CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users(deleted_at)`)
		db.Exec(`CREATE INDEX IF NOT EXISTS idx_books_deleted_at ON books(deleted_at)`)

		logrus.Info("Database connection initiated")
		instance = &DBConnection{DB: db}
	})
	return instance, err
}

func GetInstance() *DBConnection {
	if instance != nil {
		return instance
	}
	panic("Database connection not initiated")
}
