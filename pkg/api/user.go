package api

import (
	"errors"
	"net/http"

	"golang-rest-api-template/pkg/httperr"
	"golang-rest-api-template/pkg/httpresp"
	"golang-rest-api-template/pkg/middleware"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"
	"golang-rest-api-template/pkg/service"

	"github.com/gin-gonic/gin"
)

// UserHandler defines Gin handlers for auth and profile routes (HTTP layer only).
type UserHandler interface {
	LoginHandler(c *gin.Context)
	RegisterHandler(c *gin.Context)
	GetProfileHandler(c *gin.Context)
	UpdateProfileHandler(c *gin.Context)
}

type userHandler struct {
	svc *service.UserService
}

// NewUserHandler wires persistence into user HTTP handlers.
func NewUserHandler(store repository.UserPersistence) *userHandler {
	return &userHandler{svc: service.NewUserService(store)}
}

// @BasePath /api/v1

// LoginHandler godoc
// @Summary Authenticate a user
// @Schemes
// @Description Authenticates a user using username and password, returns a JWT token and user info if successful
// @Tags user
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param   user     body    models.LoginUser     true        "User login object"
// @Success 200 {object} models.LoginAPIResponse "JWT and user info in standard envelope"
// @Failure 400 {string} string "Bad Request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Router /login [post]
func (h *userHandler) LoginHandler(c *gin.Context) {
	var incoming models.LoginUser
	if err := c.ShouldBindJSON(&incoming); err != nil {
		httperr.Write(c, http.StatusBadRequest, err.Error())
		return
	}
	token, user, err := h.svc.Login(c.Request.Context(), incoming.Username, incoming.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidLogin):
			httperr.Write(c, http.StatusUnauthorized, "Invalid username or password")
		case errors.Is(err, service.ErrLoginDB), errors.Is(err, service.ErrTokenGenerate):
			httperr.Write(c, http.StatusInternalServerError, "Internal Server Error")
		default:
			httperr.Write(c, http.StatusInternalServerError, "Internal Server Error")
		}
		return
	}
	httpresp.OK(c, models.LoginResponse{Token: token, User: user})
}

// RegisterHandler godoc
// @Summary Register a new user
// @Schemes http
// @Description Registers a new user with the given username and password
// @Tags user
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param   user     body    models.LoginUser     true        "User registration object"
// @Success 201 {object} models.RegisterAPIResponse "Registration message and user info in standard envelope"
// @Failure 400 {string} string "Bad Request"
// @Failure 409 {string} string "Conflict"
// @Failure 500 {string} string "Internal Server Error"
// @Router /register [post]
func (h *userHandler) RegisterHandler(c *gin.Context) {
	var user models.LoginUser
	if err := c.ShouldBindJSON(&user); err != nil {
		httperr.Write(c, http.StatusBadRequest, err.Error())
		return
	}
	createdUser, err := h.svc.Register(c.Request.Context(), user.Username, user.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrRegisterConflict):
			httperr.Write(c, http.StatusConflict, "username already taken")
		case errors.Is(err, service.ErrRegisterHash), errors.Is(err, service.ErrRegisterSave):
			httperr.Write(c, http.StatusInternalServerError, "Could not save user")
		default:
			httperr.Write(c, http.StatusInternalServerError, "Could not save user")
		}
		return
	}
	httpresp.Created(c, models.RegisterResponse{Message: "Registration successful", User: createdUser})
}

// GetProfileHandler godoc
// @Summary Get current user profile
// @Schemes
// @Description Returns the profile information of the currently authenticated user
// @Tags user
// @Security ApiKeyAuth
// @Security BearerAuth
// @Accept  json
// @Produce  json
// @Success 200 {object} models.ProfileAPIResponse "User profile in standard envelope"
// @Failure 401 {string} string "Unauthorized"
// @Failure 404 {string} string "Not Found"
// @Failure 500 {string} string "Internal Server Error"
// @Router /me [get]
func (h *userHandler) GetProfileHandler(c *gin.Context) {
	userID, exists := c.Get(middleware.ContextUserID)
	if !exists {
		httperr.Write(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	profile, err := h.svc.GetProfile(c.Request.Context(), userID.(uint))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			httperr.Write(c, http.StatusNotFound, "User not found")
		default:
			httperr.Write(c, http.StatusInternalServerError, "Internal Server Error")
		}
		return
	}
	httpresp.OK(c, profile)
}

// UpdateProfileHandler godoc
// @Summary Update current user profile
// @Schemes
// @Description Updates the profile information of the currently authenticated user. Only display_name and email can be modified; username cannot be changed directly. Email is normalized (trim + lowercase) before saving; empty email clears the field.
// @Tags user
// @Security ApiKeyAuth
// @Security BearerAuth
// @Accept  json
// @Produce  json
// @Param   profile     body    models.UpdateProfileRequest     true        "Profile update object"
// @Success 200 {object} models.ProfileAPIResponse "Updated user profile in standard envelope"
// @Failure 400 {string} string "Bad Request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 409 {string} string "Conflict"
// @Failure 500 {string} string "Internal Server Error"
// @Router /me [patch]
func (h *userHandler) UpdateProfileHandler(c *gin.Context) {
	userID, exists := c.Get(middleware.ContextUserID)
	if !exists {
		httperr.Write(c, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperr.Write(c, http.StatusBadRequest, err.Error())
		return
	}
	updatedUser, err := h.svc.UpdateProfile(c.Request.Context(), userID.(uint), req.DisplayName, req.Email)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmptyUpdate):
			httperr.Write(c, http.StatusBadRequest, "No fields provided for update")
		case errors.Is(err, service.ErrUserNotFound):
			httperr.Write(c, http.StatusNotFound, "User not found")
		case errors.Is(err, service.ErrEmailConflict):
			httperr.Write(c, http.StatusConflict, "Email already taken")
		default:
			httperr.Write(c, http.StatusInternalServerError, "Internal Server Error")
		}
		return
	}
	httpresp.OK(c, updatedUser)
}
