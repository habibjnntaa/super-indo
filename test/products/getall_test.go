package products_test

import (
	"context"
	"fmt"
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/service"
	"superindo/internal/tools"
	"superindo/mocks"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestGetAll(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	pagination := &tools.Pagination{
		Limit: 1,
		Page:  1,
	}

	filter := &domain.FilterProduct{}

	t.Run("Success Get All Products", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)
		mockRepoRedis := new(mocks.RedisRepository)

		// Expectations
		mockRepoRedis.On("GetData", ctx, mock.Anything).Return("", redis.Nil)
		mockRepo.On("GetAll", ctx, filter, pagination).Return(nil, nil, nil)
		mockRepoRedis.On("SaveData", ctx, mock.Anything, mock.AnythingOfType("[]*domain.Products")).Return(nil)
		mockRepoRedis.On("SaveData", ctx, mock.Anything, mock.AnythingOfType("*tools.Pagination")).Return(nil)

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, mockRepoRedis, ctx)
		_, _, code, err := services.GetAll(filter, pagination, mock.Anything)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Get All Products - Database Error", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)
		mockRepoRedis := new(mocks.RedisRepository)

		// Expectations
		mockRepoRedis.On("GetData", ctx, mock.Anything).Return("", redis.Nil)
		mockRepo.On("GetAll", ctx, filter, pagination).Return(nil, nil, fmt.Errorf("db connection lost"))

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, mockRepoRedis, ctx)
		_, _, code, err := services.GetAll(filter, pagination, mock.Anything)

		assert.Error(t, err)
		assert.Equal(t, http.StatusInternalServerError, code)
		mockRepo.AssertExpectations(t)
	})
}
