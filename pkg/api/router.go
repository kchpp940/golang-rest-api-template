package api

import (
	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/config"
	"golang-rest-api-template/pkg/middleware"
	"golang-rest-api-template/pkg/repository"

	docs "golang-rest-api-template/docs"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// NewRouter builds the Gin engine with middleware, Swagger, and API routes.
// All middleware ordering and configuration is centralised in
// middleware.Chain; router.go only wires routes.
// ServerConfig is injected so the router does not read env directly.
func NewRouter(logger *zap.Logger, mongoCollection *mongo.Collection, db *gorm.DB, redisClient cache.Cache, cfg config.ServerConfig) *gin.Engine {
	books := NewBookHandler(repository.NewGormBookStore(db), redisClient)
	users := NewUserHandler(repository.NewGormUserStore(db))

	r := gin.Default()
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		panic("api: trusted proxies: " + err.Error())
	}
	registerProbeRoutes(r, db, redisClient, mongoCollection)

	chain := middleware.NewChain(middleware.NewChainConfig(logger, mongoCollection, cfg))
	chain.ApplyGlobal(r)

	docs.SwaggerInfo.BasePath = "/api/v1"
	v1 := r.Group("/api/v1")
	chain.ApplyV1Group(v1)
	{
		v1.GET("/", books.Healthcheck)
		v1.GET("/books", chain.APIKey(), books.FindBooks)
		v1.POST("/books", chain.APIKey(), chain.JWTAuth(), books.CreateBook)
		v1.GET("/books/:id", chain.APIKey(), books.FindBook)
		v1.PUT("/books/:id", chain.APIKey(), chain.JWTAuth(), books.UpdateBook)
		v1.PATCH("/books/:id", chain.APIKey(), chain.JWTAuth(), books.PatchBook)
		v1.DELETE("/books/:id", chain.APIKey(), chain.JWTAuth(), books.DeleteBook)

		v1.POST("/login", chain.APIKey(), users.LoginHandler)
		v1.POST("/register", chain.APIKey(), users.RegisterHandler)
	}
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	return r
}
