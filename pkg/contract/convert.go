package contract

import "golang-rest-api-template/pkg/models"

func BookToDTO(b *models.Book) BookDTO {
	if b == nil {
		return BookDTO{}
	}
	return BookDTO{
		ID:     b.ID,
		Title:  b.Title,
		Author: b.Author,
	}
}

func BooksToDTOs(books []models.Book) []BookDTO {
	dtos := make([]BookDTO, len(books))
	for i, b := range books {
		dtos[i] = BookToDTO(&b)
	}
	return dtos
}

func UserToDTO(u *models.User) UserDTO {
	if u == nil {
		return UserDTO{}
	}
	return UserDTO{
		ID:       u.ID,
		Username: u.Username,
	}
}
