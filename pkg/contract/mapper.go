package contract

import "golang-rest-api-template/pkg/models"

func ToBookDTO(b *models.Book) *BookDTO {
	if b == nil {
		return nil
	}
	return &BookDTO{
		ID:     b.ID,
		Title:  b.Title,
		Author: b.Author,
	}
}

func ToBookDTOList(books []models.Book) []BookDTO {
	if books == nil {
		return nil
	}
	out := make([]BookDTO, len(books))
	for i := range books {
		out[i] = BookDTO{
			ID:     books[i].ID,
			Title:  books[i].Title,
			Author: books[i].Author,
		}
	}
	return out
}
