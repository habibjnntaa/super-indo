package router

import (
	"context"
	"database/sql"
	"net/http"
	"os"
	"superindo/internal/middleware"
	"superindo/internal/tools"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	DB  *sql.DB
	RDB *redis.Client
	R   *gin.Engine
	CTX context.Context
}

func (h *Handler) Routes() {
	middleware.Add(h.R, middleware.CORSMiddleware(), middleware.Ping(h.DB))
	v1 := h.R.Group(os.Getenv("PREFIX_API"))

	v1.GET("/check-connection", h.CheckConnection)

	// Swagger
	v1.GET("/documentation/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	app, err := InitializeApp(h.DB, h.RDB, h.CTX, v1)
	if err != nil {
		// Jika gagal perakitan, aplikasi harus stop
		panic("failed to initialize app: " + err.Error())
	}

	_ = app

	// // Repository
	// redisRepository := repository.NewRedisRepository(h.RDB)
	// categoryRepository := repository.NewCategoryRepository(h.DB, redisRepository)
	// productRepository := repository.NewProductRepository(h.DB, redisRepository)

	// // Service
	// categoryService := service.NewCategoryServices(categoryRepository, redisRepository, h.CTX)
	// productService := service.NewProductServices(productRepository, categoryRepository, redisRepository, h.CTX)

	// // Handler
	// handler.CategoryRoute(categoryService, v1)
	// handler.ProductRoute(productService, v1)
}

// @Router /check-connection [get]
// @Accept json
// @Produce json
func (h *Handler) CheckConnection(c *gin.Context) {
	c.JSON(http.StatusOK, tools.Response{
		Status:  true,
		Message: "Success Check Connect to API",
	})
}
