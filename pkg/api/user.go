package api

import (
	"golang-rest-api-template/pkg/httpresp"
	"golang-rest-api-template/pkg/models"
	"golang-rest-api-template/pkg/repository"
	"golang-rest-api-template/pkg/service"

	"github.com/gin-gonic/gin"
)

// UserHandler defines Gin handlers for auth routes (HTTP layer only).
type UserHandler interface {
	LoginHandler(c *gin.Context)
	RegisterHandler(c *gin.Context)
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
// @Description Authenticates a user using username and password, returns a JWT token if successful
// @Tags user
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param   user     body    models.LoginUser     true        "User login object"
// @Success 200 {object} models.LoginAPIResponse "JWT in standard envelope"
// @Failure 400 {string} string "Bad Request"
// @Failure 401 {string} string "Unauthorized"
// @Failure 500 {string} string "Internal Server Error"
// @Router /login [post]
func (h *userHandler) LoginHandler(c *gin.Context) {
	incoming, ok := MustBindJSON[models.LoginUser](c)
	if !ok {
		return
	}
	token, err := h.svc.Login(c.Request.Context(), incoming.Username, incoming.Password)
	if err != nil {
		writeLoginError(c, err)
		return
	}
	httpresp.OK(c, models.LoginTokenBody{Token: token})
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
// @Success 201 {object} models.RegisterAPIResponse "Registration message in standard envelope"
// @Failure 400 {string} string "Bad Request"
// @Failure 409 {string} string "Conflict"
// @Failure 500 {string} string "Internal Server Error"
// @Router /register [post]
func (h *userHandler) RegisterHandler(c *gin.Context) {
	user, ok := MustBindJSON[models.LoginUser](c)
	if !ok {
		return
	}
	if err := h.svc.Register(c.Request.Context(), user.Username, user.Password); err != nil {
		writeRegisterError(c, err)
		return
	}
	httpresp.Created(c, models.RegisterSuccessBody{Message: "Registration successful"})
}
