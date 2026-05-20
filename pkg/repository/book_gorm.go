package repository

import (
	"errors"

	"golang-rest-api-template/pkg/models"

	"gorm.io/gorm"
)

// GormBookStore implements BookPersistence using GORM.
type GormBookStore struct {
	db *gorm.DB
}

// NewGormBookStore returns a BookPersistence backed by db.
func NewGormBookStore(db *gorm.DB) *GormBookStore {
	return &GormBookStore{db: db}
}

func (s *GormBookStore) List(offset, limit int) ([]models.Book, error) {
	var out []models.Book
	err := s.db.Offset(offset).Limit(limit).Find(&out).Error
	return out, err
}

func (s *GormBookStore) Create(book *models.Book) error {
	return s.db.Create(book).Error
}

func (s *GormBookStore) FirstByID(id uint) (*models.Book, error) {
	var book models.Book
	if err := s.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (s *GormBookStore) UpdateFields(id uint, title, author string) (*models.Book, error) {
	result := s.db.Model(&models.Book{}).Where("id = ?", id).Updates(models.Book{Title: title, Author: author})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var book models.Book
	if err := s.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (s *GormBookStore) PatchFields(id uint, title, author *string) (*models.Book, error) {
	if title == nil && author == nil {
		var book models.Book
		if err := s.db.First(&book, id).Error; err != nil {
			return nil, err
		}
		return &book, nil
	}
	updates := map[string]interface{}{}
	if title != nil {
		updates["title"] = *title
	}
	if author != nil {
		updates["author"] = *author
	}
	result := s.db.Model(&models.Book{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var book models.Book
	if err := s.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (s *GormBookStore) DeleteByID(id uint) error {
	result := s.db.Delete(&models.Book{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// IsBookNotFound reports whether err is a missing-book lookup from GORM.
func IsBookNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
