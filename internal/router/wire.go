//go:build wireinject
// +build wireinject

package router

import (
	"context"
	"database/sql"
	"superindo/internal/handler"
	"superindo/internal/repository"
	"superindo/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

// Buat struct pembungkus
type App struct {
	CategoryHandler *handler.CategoryHandler
	ProductHandler  *handler.ProductHandler
}

func NewApp(cat *handler.CategoryHandler, prod *handler.ProductHandler) *App {
	return &App{
		CategoryHandler: cat,
		ProductHandler:  prod,
	}
}

func InitializeApp(db *sql.DB, rdb *redis.Client, ctx context.Context, v1 *gin.RouterGroup) (*App, error) {
	wire.Build(
		repository.RedisRepositorySet,
		repository.CategoryRepositorySet,
		repository.ProductRepositorySet,
		service.CategoryServiceSet,
		service.ProductServiceSet,
		handler.CategoryHandlerSet,
		handler.ProductHandlerSet,
		NewApp,
	)

	return &App{}, nil
}
