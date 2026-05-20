package api

import (
	"time"

	"golang-rest-api-template/pkg/cache"
	"golang-rest-api-template/pkg/middleware"
	"golang-rest-api-template/pkg/repository"

	docs "golang-rest-api-template/docs"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"golang.org/x/time/rate"
)

// NewRouter builds the Gin engine with middleware, Swagger, and API routes.
// trustedProxies is the list of upstream CIDRs/IPs that may set X-Forwarded-For.
// maxBodyBytes is the maximum request body size in bytes.
// requestTimeout is the per-request context timeout for /api/v1 routes; 0 disables.
func NewRouter(
	logger *zap.Logger,
	mongoCollection *mongo.Collection,
	db *gorm.DB,
	redisClient cache.Cache,
	trustedProxies []string,
	maxBodyBytes int64,
	requestTimeout time.Duration,
) *gin.Engine {
	books := NewBookHandler(repository.NewGormBookStore(db), redisClient)
	users := NewUserHandler(repository.NewGormUserStore(db))

	r := gin.Default()
	if err := configureTrustedProxies(r, trustedProxies); err != nil {
		panic("api: trusted proxies: " + err.Error())
	}
	registerProbeRoutes(r, db, redisClient, mongoCollection)

	r.Use(middleware.MaxRequestBody(maxBodyBytes))
	r.Use(middleware.RequestID())

	//r.Use(gin.Logger())
	r.Use(middleware.Logger(logger, mongoCollection))
	if gin.Mode() == gin.ReleaseMode {
		r.Use(middleware.Security())
		r.Use(middleware.Xss())
	}
	r.Use(middleware.Cors())
	r.Use(middleware.RateLimiter(rate.Every(1*time.Minute), 60)) // 60 requests per minute

	docs.SwaggerInfo.BasePath = "/api/v1"
	v1 := r.Group("/api/v1")
	v1.Use(middleware.RequestContextTimeout(requestTimeout))
	{
		v1.GET("/", books.Healthcheck)
		v1.GET("/books", middleware.APIKeyAuth(), books.FindBooks)
		v1.POST("/books", middleware.APIKeyAuth(), middleware.JWTAuth(), books.CreateBook)
		v1.GET("/books/:id", middleware.APIKeyAuth(), books.FindBook)
		v1.PUT("/books/:id", middleware.APIKeyAuth(), middleware.JWTAuth(), books.UpdateBook)
		v1.PATCH("/books/:id", middleware.APIKeyAuth(), middleware.JWTAuth(), books.PatchBook)
		v1.DELETE("/books/:id", middleware.APIKeyAuth(), middleware.JWTAuth(), books.DeleteBook)

		v1.POST("/login", middleware.APIKeyAuth(), users.LoginHandler)
		v1.POST("/register", middleware.APIKeyAuth(), users.RegisterHandler)
	}
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	return r
}

// configureTrustedProxies sets which upstreams may influence ClientIP via
// X-Forwarded-For and related headers. A nil/empty list means no proxies are
// trusted (equivalent to SetTrustedProxies(nil)), so ClientIP reflects the
// direct TCP peer only.
func configureTrustedProxies(engine *gin.Engine, proxies []string) error {
	if len(proxies) == 0 {
		return engine.SetTrustedProxies(nil)
	}
	return engine.SetTrustedProxies(proxies)
}
