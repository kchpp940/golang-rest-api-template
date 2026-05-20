package repository

import (
	"errors"

	"golang-rest-api-template/pkg/models"

	"gorm.io/gorm"
)

type GormBookStore struct {
	db *gorm.DB
}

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

// FirstByIDAndOwner finds a book with WHERE id=? AND owner_id=?.
// Returns gorm.ErrRecordNotFound if the book does not exist or belongs
// to a different owner. Callers can use IsBookNotFound to check.
func (s *GormBookStore) FirstByIDAndOwner(id, ownerID uint) (*models.Book, error) {
	var book models.Book
	err := s.db.Where("id = ? AND owner_id = ?", id, ownerID).First(&book).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}

// UpdateFields updates title and author without owner check (legacy).
func (s *GormBookStore) UpdateFields(id uint, title, author string) (*models.Book, error) {
	book, err := s.FirstByID(id)
	if err != nil {
		return nil, err
	}
	if err := s.db.Model(book).Updates(models.Book{Title: title, Author: author}).Error; err != nil {
		return nil, err
	}
	book.Title = title
	book.Author = author
	return book, nil
}

// UpdateFieldsByOwner updates title and author with WHERE id=? AND owner_id=?.
// Returns ErrBookNotOwned when the book exists but the owner does not match.
func (s *GormBookStore) UpdateFieldsByOwner(id, ownerID uint, title, author string) (*models.Book, error) {
	result := s.db.Model(&models.Book{}).
		Where("id = ? AND owner_id = ?", id, ownerID).
		Updates(models.Book{Title: title, Author: author})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		var exists models.Book
		if err := s.db.First(&exists, id).Error; err != nil {
			return nil, err
		}
		return nil, ErrBookNotOwned
	}
	var book models.Book
	if err := s.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

// PatchFields applies partial updates without owner check (legacy).
func (s *GormBookStore) PatchFields(id uint, title, author *string) (*models.Book, error) {
	book, err := s.FirstByID(id)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{}
	if title != nil {
		updates["title"] = *title
	}
	if author != nil {
		updates["author"] = *author
	}
	if len(updates) == 0 {
		return book, nil
	}
	if err := s.db.Model(book).Updates(updates).Error; err != nil {
		return nil, err
	}
	if title != nil {
		book.Title = *title
	}
	if author != nil {
		book.Author = *author
	}
	return book, nil
}

// PatchFieldsByOwner applies partial updates with WHERE id=? AND owner_id=?.
// Returns ErrBookNotOwned when the book exists but the owner does not match.
func (s *GormBookStore) PatchFieldsByOwner(id, ownerID uint, title, author *string) (*models.Book, error) {
	updates := map[string]interface{}{}
	if title != nil {
		updates["title"] = *title
	}
	if author != nil {
		updates["author"] = *author
	}
	if len(updates) == 0 {
		var book models.Book
		err := s.db.Where("id = ? AND owner_id = ?", id, ownerID).First(&book).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				var exists models.Book
				if err2 := s.db.First(&exists, id).Error; err2 != nil {
					return nil, err2
				}
				return nil, ErrBookNotOwned
			}
			return nil, err
		}
		return &book, nil
	}
	result := s.db.Model(&models.Book{}).
		Where("id = ? AND owner_id = ?", id, ownerID).
		Updates(updates)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		var exists models.Book
		if err := s.db.First(&exists, id).Error; err != nil {
			return nil, err
		}
		return nil, ErrBookNotOwned
	}
	var book models.Book
	if err := s.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

// DeleteByID deletes without owner check (legacy).
func (s *GormBookStore) DeleteByID(id uint) error {
	book, err := s.FirstByID(id)
	if err != nil {
		return err
	}
	return s.db.Delete(book).Error
}

// DeleteByIDAndOwner deletes with WHERE id=? AND owner_id=?.
// Returns ErrBookNotOwned when the book exists but the owner does not match.
func (s *GormBookStore) DeleteByIDAndOwner(id, ownerID uint) error {
	result := s.db.Where("id = ? AND owner_id = ?", id, ownerID).Delete(&models.Book{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var exists models.Book
		if err := s.db.First(&exists, id).Error; err != nil {
			return err
		}
		return ErrBookNotOwned
	}
	return nil
}

// IsBookNotFound reports whether err is a missing-book lookup from GORM.
func IsBookNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
