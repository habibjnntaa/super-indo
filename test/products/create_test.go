package products_test

import (
	"context"
	"fmt"
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/service"
	"superindo/mocks"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	data := &domain.FormProduct{
		CategoryID: uuid.New().String(),
		Name:       "testing category name",
		Price:      1000,
	}

	t.Run("Success Create Product", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)

		// Expectations
		mockRepoCategory.On("GetDetail", ctx, mock.Anything).Return(nil, http.StatusOK, nil)
		mockRepo.On("Create", ctx, data).Return(nil)

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, nil, ctx)
		code, err := services.Create(data)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Create Product - Category not found", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)

		// Expectations
		mockRepoCategory.On("GetDetail", ctx, mock.Anything).Return(nil, http.StatusNotFound, fmt.Errorf("category not found"))

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, nil, ctx)
		code, err := services.Create(data)

		assert.Error(t, err)
		assert.Equal(t, http.StatusNotFound, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Create Product - Database Error", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)

		// Expectations
		mockRepoCategory.On("GetDetail", ctx, mock.Anything).Return(nil, http.StatusInternalServerError, fmt.Errorf("db connection lost"))

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, nil, ctx)
		code, err := services.Create(data)

		assert.Error(t, err)
		assert.Equal(t, http.StatusInternalServerError, code)
		mockRepo.AssertExpectations(t)
	})
}
