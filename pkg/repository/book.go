package repository

import (
	"time"

	"golang-rest-api-template/pkg/models"
)

//go:generate go run -mod=mod go.uber.org/mock/mockgen@v0.6.0 -destination=mock_persistence.go -package=repository golang-rest-api-template/pkg/repository BookPersistence,UserPersistence

// BookQueryFilter represents structured filtering conditions for book queries.
// All fields are optional; nil/zero values mean the condition is not applied.
type BookQueryFilter struct {
	Author        *string
	TitleKeyword  *string
	CreatedAfter  *time.Time
	CreatedBefore *time.Time
}

// IsEmpty reports whether all filter conditions are unset.
func (f BookQueryFilter) IsEmpty() bool {
	return f.Author == nil && f.TitleKeyword == nil && f.CreatedAfter == nil && f.CreatedBefore == nil
}

// BookPersistence is persistence for books without HTTP or Gin.
type BookPersistence interface {
	List(offset, limit int, filter BookQueryFilter) ([]models.Book, error)
	Create(book *models.Book) error
	FirstByID(id uint) (*models.Book, error)
	UpdateFields(id uint, title, author string) (*models.Book, error)
	PatchFields(id uint, title, author *string) (*models.Book, error)
	DeleteByID(id uint) error
}
