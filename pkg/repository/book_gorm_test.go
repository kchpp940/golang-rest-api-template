package repository

import (
	"sync"
	"testing"

	"golang-rest-api-template/pkg/models"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func testBookDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	if !assert.NoError(t, db.AutoMigrate(&models.Book{})) {
		t.FailNow()
	}
	return db
}

func TestGormBookStoreListCreateFirstByID(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)

	assert.NoError(t, s.Create(&models.Book{OwnerID: 1, Title: "A", Author: "1"}))
	assert.NoError(t, s.Create(&models.Book{OwnerID: 1, Title: "B", Author: "2"}))

	list, err := s.List(0, 10)
	if !assert.NoError(t, err) {
		return
	}
	if !assert.Len(t, list, 2) {
		return
	}

	got, err := s.FirstByID(list[0].ID)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, list[0].Title, got.Title)
}

func TestGormBookStoreFirstByIDNotFound(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)

	_, err := s.FirstByID(999)
	assert.Error(t, err)
	assert.True(t, IsBookNotFound(err))
}

func TestGormBookStoreListOffsetLimit(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	for i := 0; i < 5; i++ {
		assert.NoError(t, s.Create(&models.Book{OwnerID: 1, Title: string(rune('A' + i)), Author: "x"}))
	}

	page, err := s.List(1, 2)
	if !assert.NoError(t, err) {
		return
	}
	assert.Len(t, page, 2)
}

func TestGormBookStoreUpdateFields(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 1, Title: "old", Author: "old"}
	assert.NoError(t, s.Create(b))

	out, err := s.UpdateFields(b.ID, "newt", "newa")
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "newt", out.Title)
	assert.Equal(t, "newa", out.Author)

	reloaded, err := s.FirstByID(b.ID)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "newt", reloaded.Title)
}

func TestGormBookStoreUpdateFieldsNotFound(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)

	_, err := s.UpdateFields(42, "x", "y")
	assert.Error(t, err)
	assert.True(t, IsBookNotFound(err))
}

func TestGormBookStorePatchFieldsTitleOnly(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 1, Title: "orig", Author: "keep"}
	assert.NoError(t, s.Create(b))
	newTitle := "patched"
	out, err := s.PatchFields(b.ID, &newTitle, nil)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "patched", out.Title)
	assert.Equal(t, "keep", out.Author)
	reloaded, err := s.FirstByID(b.ID)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "patched", reloaded.Title)
	assert.Equal(t, "keep", reloaded.Author)
}

func TestGormBookStorePatchFieldsAuthorOnly(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 1, Title: "keep", Author: "orig"}
	assert.NoError(t, s.Create(b))
	newAuthor := "new-author"
	out, err := s.PatchFields(b.ID, nil, &newAuthor)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, "keep", out.Title)
	assert.Equal(t, "new-author", out.Author)
}

func TestGormBookStoreDeleteByID(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 1, Title: "gone", Author: "soon"}
	assert.NoError(t, s.Create(b))

	assert.NoError(t, s.DeleteByID(b.ID))
	_, err := s.FirstByID(b.ID)
	assert.True(t, IsBookNotFound(err))
}

func TestGormBookStoreDeleteByIDNotFound(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)

	err := s.DeleteByID(99)
	assert.Error(t, err)
	assert.True(t, IsBookNotFound(err))
}

func TestGormBookStoreListConcurrent(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	assert.NoError(t, s.Create(&models.Book{OwnerID: 1, Title: "c", Author: "c"}))

	var wg sync.WaitGroup
	const n = 32
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, err := s.List(0, 10)
			assert.NoError(t, err)
		}()
	}
	wg.Wait()
}

func TestGormBookStoreFirstByIDAndOwnerSuccess(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 42, Title: "owned", Author: "me"}
	assert.NoError(t, s.Create(b))

	got, err := s.FirstByIDAndOwner(b.ID, 42)
	assert.NoError(t, err)
	assert.Equal(t, "owned", got.Title)
	assert.Equal(t, uint(42), got.OwnerID)
}

func TestGormBookStoreFirstByIDAndOwnerWrongOwner(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 1, Title: "mine", Author: "a"}
	assert.NoError(t, s.Create(b))

	_, err := s.FirstByIDAndOwner(b.ID, 99)
	assert.Error(t, err)
	assert.True(t, IsBookNotFound(err))
}

func TestGormBookStoreFirstByIDAndOwnerNotFound(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)

	_, err := s.FirstByIDAndOwner(999, 1)
	assert.Error(t, err)
	assert.True(t, IsBookNotFound(err))
}

func TestGormBookStoreUpdateFieldsByOwnerSuccess(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 5, Title: "old", Author: "old"}
	assert.NoError(t, s.Create(b))

	out, err := s.UpdateFieldsByOwner(b.ID, 5, "newt", "newa")
	assert.NoError(t, err)
	assert.Equal(t, "newt", out.Title)
	assert.Equal(t, "newa", out.Author)
}

func TestGormBookStoreUpdateFieldsByOwnerWrongOwner(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 1, Title: "t", Author: "a"}
	assert.NoError(t, s.Create(b))

	_, err := s.UpdateFieldsByOwner(b.ID, 99, "x", "y")
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrBookNotOwned)
}

func TestGormBookStoreUpdateFieldsByOwnerNotFound(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)

	_, err := s.UpdateFieldsByOwner(999, 1, "x", "y")
	assert.Error(t, err)
	assert.True(t, IsBookNotFound(err))
}

func TestGormBookStorePatchFieldsByOwnerSuccess(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 7, Title: "orig", Author: "orig"}
	assert.NoError(t, s.Create(b))

	newTitle := "patched"
	out, err := s.PatchFieldsByOwner(b.ID, 7, &newTitle, nil)
	assert.NoError(t, err)
	assert.Equal(t, "patched", out.Title)
	assert.Equal(t, "orig", out.Author)
}

func TestGormBookStorePatchFieldsByOwnerWrongOwner(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 1, Title: "t", Author: "a"}
	assert.NoError(t, s.Create(b))

	newTitle := "x"
	_, err := s.PatchFieldsByOwner(b.ID, 99, &newTitle, nil)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrBookNotOwned)
}

func TestGormBookStoreDeleteByIDAndOwnerSuccess(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 3, Title: "gone", Author: "soon"}
	assert.NoError(t, s.Create(b))

	assert.NoError(t, s.DeleteByIDAndOwner(b.ID, 3))
	_, err := s.FirstByID(b.ID)
	assert.True(t, IsBookNotFound(err))
}

func TestGormBookStoreDeleteByIDAndOwnerWrongOwner(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)
	b := &models.Book{OwnerID: 1, Title: "t", Author: "a"}
	assert.NoError(t, s.Create(b))

	err := s.DeleteByIDAndOwner(b.ID, 99)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrBookNotOwned)
}

func TestGormBookStoreDeleteByIDAndOwnerNotFound(t *testing.T) {
	db := testBookDB(t)
	s := NewGormBookStore(db)

	err := s.DeleteByIDAndOwner(999, 1)
	assert.Error(t, err)
	assert.True(t, IsBookNotFound(err))
}

func TestErrBookNotOwnedIsDistinct(t *testing.T) {
	assert.NotEqual(t, ErrBookNotOwned, ErrUserUsernameConflict)
}
