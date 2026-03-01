package repository

import (
	"book-apps/infrastructure/database"
	"book-apps/internal/domain"
	"book-apps/utils"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type BookRepository struct {
	db *database.DBConnection
}

func NewBookRepository(db *database.DBConnection) domain.BookRepository {
	return &BookRepository{db: db}
}

func (r *BookRepository) Create(book *domain.Book) error {
	if err := r.db.DB.Create(book).Error; err != nil {
		logrus.WithFields(logrus.Fields{
			"book_id": book.ID,
			"error":   err.Error(),
		}).Error("Failed to create book")
		return err
	}
	return nil
}

func (r *BookRepository) FindByID(id string) (*domain.Book, error) {
	var book domain.Book
	if err := r.db.DB.Where("id = ? AND deleted_at IS NULL", id).First(&book).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		logrus.WithFields(logrus.Fields{
			"book_id": id,
			"error":   err.Error(),
		}).Error("Failed to find book by ID")
		return nil, err
	}
	return &book, nil
}

func (r *BookRepository) FindAll(filter domain.BookFilter) ([]domain.Book, int64, error) {
	var books []domain.Book
	var total int64

	query := r.db.DB.Model(&domain.Book{}).Where("deleted_at IS NULL")

	// Apply filters
	if filter.Author != "" {
		query = query.Where("author ILIKE ?", "%"+filter.Author+"%")
	}
	if filter.Title != "" {
		query = query.Where("title ILIKE ?", "%"+filter.Title+"%")
	}

	// Count total
	if err := query.Count(&total).Error; err != nil {
		logrus.WithField("error", err.Error()).Error("Failed to count books")
		return nil, 0, err
	}

	// Apply pagination
	offset := (filter.Page - 1) * filter.Limit
	if err := query.Offset(offset).Limit(filter.Limit).Order("id ASC").Find(&books).Error; err != nil {
		logrus.WithFields(logrus.Fields{
			"page":  filter.Page,
			"limit": filter.Limit,
			"error": err.Error(),
		}).Error("Failed to fetch books")
		return nil, 0, err
	}

	return books, total, nil
}

func (r *BookRepository) Update(book *domain.Book) error {
	if err := r.db.DB.Save(book).Error; err != nil {
		logrus.WithFields(logrus.Fields{
			"book_id": book.ID,
			"error":   err.Error(),
		}).Error("Failed to update book")
		return err
	}
	return nil
}

func (r *BookRepository) Delete(id string) error {
	if err := r.db.DB.Model(&domain.Book{}).Where("id = ?", id).Update("deleted_at", utils.TimeNowString()).Error; err != nil {
		logrus.WithFields(logrus.Fields{
			"book_id": id,
			"error":   err.Error(),
		}).Error("Failed to delete book")
		return err
	}
	return nil
}

func (r *BookRepository) FindByISBN(isbn string) (*domain.Book, error) {
	var book domain.Book
	if err := r.db.DB.Where("isbn = ? AND deleted_at IS NULL", isbn).First(&book).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		logrus.WithFields(logrus.Fields{
			"isbn":  isbn,
			"error": err.Error(),
		}).Error("Failed to find book by ISBN")
		return nil, err
	}
	return &book, nil
}
