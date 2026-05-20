package api

import (
	"bytes"
	"encoding/json"
	"golang-rest-api-template/pkg/auth"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"gorm.io/driver/sqlite"
)

func TestNewUserHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUsers := repository.NewMockUserPersistence(ctrl)

	h := NewUserHandler(mockUsers)

	assert.NotNil(t, h, "NewUserHandler should return a non-nil *userHandler")
}

func TestLoginHandlerSuccess(t *testing.T) {
	// Set up real in-memory DB
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	h := NewUserHandler(repository.NewGormUserStore(db))

	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/login", h.LoginHandler)

	hashedPassword, _ := auth.HashPassword("password")
	user := models.User{Username: "testuser", NormalizedUsername: "testuser", Password: hashedPassword}
	db.Create(&user)

	loginUser := models.LoginUser{Username: "testuser", Password: "password"}
	requestBody, _ := json.Marshal(loginUser)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var loginBody struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &loginBody))
	assert.NotEmpty(t, loginBody.Data.Token)
}

func TestLoginHandlerInvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUsers := repository.NewMockUserPersistence(ctrl)
	h := NewUserHandler(mockUsers)

	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/login", h.LoginHandler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "error")
}

func TestLoginHandlerBindValidationLoginUser(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUsers := repository.NewMockUserPersistence(ctrl)
	h := NewUserHandler(mockUsers)

	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/login", h.LoginHandler)

	// Missing password — binding is on models.LoginUser, not models.User
	body, _ := json.Marshal(map[string]string{"username": "onlyuser"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Password")
}

func TestLoginHandlerUserNotFound(t *testing.T) {
	// Set up real in-memory DB
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	h := NewUserHandler(repository.NewGormUserStore(db))

	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/login", h.LoginHandler)

	loginUser := models.LoginUser{Username: "nonexistent", Password: "password"}
	requestBody, _ := json.Marshal(loginUser)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid username or password")
}

func TestLoginHandlerWrongPassword(t *testing.T) {
	// Set up real in-memory DB
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	h := NewUserHandler(repository.NewGormUserStore(db))

	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/login", h.LoginHandler)

	hashedPassword, _ := auth.HashPassword("correctpassword")
	user := models.User{Username: "testuser", NormalizedUsername: "testuser", Password: hashedPassword}
	db.Create(&user)

	loginUser := models.LoginUser{Username: "testuser", Password: "wrongpassword"}
	requestBody, _ := json.Marshal(loginUser)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "Invalid username or password")
}

func TestRegisterHandlerInvalidJSON(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUsers := repository.NewMockUserPersistence(ctrl)
	h := NewUserHandler(mockUsers)

	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/register", h.RegisterHandler)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/register", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "error")
}

func TestRegisterHandlerDBError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUsers := repository.NewMockUserPersistence(ctrl)
	h := NewUserHandler(mockUsers)

	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/register", h.RegisterHandler)

	loginUser := models.LoginUser{Username: "newuser", Password: "password"}
	requestBody, _ := json.Marshal(loginUser)

	mockUsers.EXPECT().Create(gomock.Any()).Return(gorm.ErrInvalidDB)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(requestBody))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "Could not save user")
	assert.NotContains(t, body, "ErrInvalidDB")
}

func TestRegisterHandlerUsernameNormalization(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "register_normalize.sqlite")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	h := NewUserHandler(repository.NewGormUserStore(db))
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/register", h.RegisterHandler)
	r.POST("/login", h.LoginHandler)

	login := models.LoginUser{Username: " Alice ", Password: "hunter2!aa"}
	payload, err := json.Marshal(login)
	if err != nil {
		t.Fatal(err)
	}

	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(payload))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusCreated, w1.Code)

	var u models.User
	db.First(&u)
	assert.Equal(t, "alice", u.Username)

	loginAttempts := []string{"Alice", "ALICE", " alice", "alice "}
	for _, username := range loginAttempts {
		t.Run("login with "+username, func(t *testing.T) {
			loginBody := models.LoginUser{Username: username, Password: "hunter2!aa"}
			body, _ := json.Marshal(loginBody)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}

func TestRegisterHandlerDuplicateUsernameAfterNormalization(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "register_dup_normalize.sqlite")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	h := NewUserHandler(repository.NewGormUserStore(db))
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/register", h.RegisterHandler)

	first := models.LoginUser{Username: "alice", Password: "hunter2!aa"}
	firstPayload, _ := json.Marshal(first)
	w1 := httptest.NewRecorder()
	req1, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(firstPayload))
	req1.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w1, req1)
	assert.Equal(t, http.StatusCreated, w1.Code)

	duplicates := []string{"Alice", "ALICE", " alice ", "Alice "}
	for _, username := range duplicates {
		t.Run("register duplicate "+username, func(t *testing.T) {
			dup := models.LoginUser{Username: username, Password: "otherpass"}
			payload, _ := json.Marshal(dup)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(payload))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusConflict, w.Code)
			assert.Contains(t, w.Body.String(), "username already taken")
		})
	}
}

func TestLoginHandlerEmptyUsername(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	h := NewUserHandler(repository.NewGormUserStore(db))
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/login", h.LoginHandler)

	whitespaceInputs := []string{" ", "   ", "\t", "\n", " \t "}
	for _, username := range whitespaceInputs {
		t.Run("login with whitespace '"+username+"'", func(t *testing.T) {
			loginUser := models.LoginUser{Username: username, Password: "password"}
			body, _ := json.Marshal(loginUser)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), "Username must not be empty")
		})
	}
}

func TestRegisterHandlerEmptyUsername(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	h := NewUserHandler(repository.NewGormUserStore(db))
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/register", h.RegisterHandler)

	whitespaceInputs := []string{" ", "   ", "\t", "\n", " \t "}
	for _, username := range whitespaceInputs {
		t.Run("register with whitespace '"+username+"'", func(t *testing.T) {
			loginUser := models.LoginUser{Username: username, Password: "password"}
			body, _ := json.Marshal(loginUser)
			w := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), "Username must not be empty")
		})
	}
}

func TestRegisterHandlerDuplicateUsername(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "register_dup.sqlite")
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&models.User{}); err != nil {
		t.Fatal(err)
	}

	h := NewUserHandler(repository.NewGormUserStore(db))
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/register", h.RegisterHandler)

	login := models.LoginUser{Username: "alice", Password: "hunter2!aa"}
	payload, err := json.Marshal(login)
	if err != nil {
		t.Fatal(err)
	}

	req := func() *http.Request {
		req, err := http.NewRequest(http.MethodPost, "/register", bytes.NewBuffer(payload))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		return req
	}

	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req())
	assert.Equal(t, http.StatusCreated, w1.Code)

	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req())
	assert.Equal(t, http.StatusConflict, w2.Code)
	assert.Contains(t, w2.Body.String(), "username already taken")
}
