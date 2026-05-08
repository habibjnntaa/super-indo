package categories_test

import (
	"context"
	"fmt"
	"net/http"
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

	// t.Run("Success Get All Categories - No Pagination", func(t *testing.T) {
	// 	mockRepo := new(mocks.CategoryRepository)
	// 	mockRepoRedis := new(mocks.RedisRepository)

	// 	// Expectations
	// 	mockRepoRedis.On("GetData", ctx, "").Return("", redis.Nil)
	// 	mockRepo.On("GetAll", ctx, tools.Pagination{}).Return(data, nil, nil)
	// 	mockRepoRedis.On("SaveData", ctx, "", data).Return(nil)
	// 	mockRepoRedis.On("SaveData", ctx, "", data).Return(nil)

	// 	// Service
	// 	services := service.NewCategoryServices(mockRepo, mockRepoRedis, ctx)
	// 	_, _, code, err := services.GetAll(pagination, "")

	// 	fmt.Printf("error: %v\n", err)

	// 	assert.NoError(t, err)
	// 	assert.Equal(t, http.StatusOK, code)
	// 	mockRepo.AssertExpectations(t)
	// })

	t.Run("Success Get All Categories", func(t *testing.T) {
		mockRepo := new(mocks.CategoryRepository)
		mockRepoRedis := new(mocks.RedisRepository)

		// Expectations
		mockRepoRedis.On("GetData", ctx, mock.Anything).Return("", redis.Nil)
		mockRepo.On("GetAll", ctx, pagination).Return(nil, nil, nil)
		mockRepoRedis.On("SaveData", ctx, mock.Anything, mock.AnythingOfType("[]*domain.Category")).Return(nil)
		mockRepoRedis.On("SaveData", ctx, mock.Anything, mock.AnythingOfType("*tools.Pagination")).Return(nil)

		// Service
		services := service.NewCategoryServices(mockRepo, mockRepoRedis, ctx)
		_, _, code, err := services.GetAll(pagination, "")

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Get All Categories - Database Error", func(t *testing.T) {
		mockRepo := new(mocks.CategoryRepository)
		mockRepoRedis := new(mocks.RedisRepository)

		// Expectations
		mockRepoRedis.On("GetData", ctx, mock.Anything).Return("", redis.Nil)
		mockRepo.On("GetAll", ctx, pagination).Return(nil, nil, fmt.Errorf("db connection lost"))

		// Service
		services := service.NewCategoryServices(mockRepo, mockRepoRedis, ctx)
		_, _, code, err := services.GetAll(pagination, "")

		assert.Error(t, err)
		assert.Equal(t, http.StatusInternalServerError, code)
		mockRepo.AssertExpectations(t)
	})
}
