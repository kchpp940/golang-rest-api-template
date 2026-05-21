package api

import (
	"os"
	"strings"

	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/middleware"
	"golang-rest-api-template/pkg/repository"

	docs "golang-rest-api-template/docs"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"
)

// NewRouter builds the Gin engine with middleware, Swagger, and API routes.
// The middleware chain is fully configured by the caller (e.g. config layer from env)
// and injected as a dependency - this function does not read environment variables.
func NewRouter(chain middleware.ChainConfig, db *gorm.DB, redisClient cache.Cache) *gin.Engine {
	books := NewBookHandler(repository.NewGormBookStore(db), redisClient)
	users := NewUserHandler(repository.NewGormUserStore(db))

	r := gin.Default()
	if err := configureTrustedProxies(r); err != nil {
		panic("api: trusted proxies: " + err.Error())
	}
	registerProbeRoutes(r, db, redisClient, chain.Logger.MongoCollection)

	r.Use(chain.GlobalHandlers()...)

	docs.SwaggerInfo.BasePath = "/api/v1"
	v1 := r.Group("/api/v1")
	v1.Use(middleware.RequestContextTimeout(chain.RequestTimeout.Duration))
	{
		authChain := middleware.NewChainBuilder().
			WithoutJWTAuth().
			WithAPIKeyAuth()

		fullAuthChain := middleware.NewChainBuilder().
			WithAPIKeyAuth().
			WithJWTAuth()

		if !chain.APIKeyAuth.Enabled {
			authChain.WithoutAPIKeyAuth()
			fullAuthChain.WithoutAPIKeyAuth()
		}
		if !chain.JWTAuth.Enabled {
			fullAuthChain.WithoutJWTAuth()
		}

		authChainConfig := authChain.Build()
		fullAuthChainConfig := fullAuthChain.Build()

		v1.GET("/", books.Healthcheck)
		v1.GET("/books", append(authChainConfig.AuthHandlers(), books.FindBooks)...)
		v1.POST("/books", append(fullAuthChainConfig.FullAuthHandlers(), books.CreateBook)...)
		v1.GET("/books/:id", append(authChainConfig.AuthHandlers(), books.FindBook)...)
		v1.PUT("/books/:id", append(fullAuthChainConfig.FullAuthHandlers(), books.UpdateBook)...)
		v1.PATCH("/books/:id", append(fullAuthChainConfig.FullAuthHandlers(), books.PatchBook)...)
		v1.DELETE("/books/:id", append(fullAuthChainConfig.FullAuthHandlers(), books.DeleteBook)...)

		v1.POST("/login", append(authChainConfig.AuthHandlers(), users.LoginHandler)...)
		v1.POST("/register", append(authChainConfig.AuthHandlers(), users.RegisterHandler)...)
	}
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	return r
}

// configureTrustedProxies sets which upstreams may influence ClientIP via
// X-Forwarded-For and related headers. If GIN_TRUSTED_PROXIES is unset or
// blank, no proxies are trusted (equivalent to SetTrustedProxies(nil)), so
// ClientIP reflects the direct TCP peer only. Otherwise the value is a
// comma-separated list of IPs or CIDRs accepted by gin.Engine.SetTrustedProxies.
func configureTrustedProxies(engine *gin.Engine) error {
	raw := strings.TrimSpace(os.Getenv("GIN_TRUSTED_PROXIES"))
	if raw == "" {
		return engine.SetTrustedProxies(nil)
	}
	var list []string
	for _, p := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(p); s != "" {
			list = append(list, s)
		}
	}
	return engine.SetTrustedProxies(list)
}
