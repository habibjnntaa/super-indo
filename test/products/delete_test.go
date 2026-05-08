package products_test

import (
	"context"
	"fmt"
	"net/http"
	"superindo/internal/service"
	"superindo/mocks"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestDelete(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	id := uuid.New()

	t.Run("Success Delete Product", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, id).Return(nil, http.StatusOK, nil)
		mockRepo.On("Delete", ctx, id).Return(nil)

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, nil, ctx)
		code, err := services.Delete(id)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusNoContent, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Delete Product - ID Not Found", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, id).Return(nil, http.StatusNotFound, fmt.Errorf("Product not found"))

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, nil, ctx)
		code, err := services.Delete(id)

		assert.Error(t, err)
		assert.Equal(t, http.StatusNotFound, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Delete Product - Database Error", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, id).Return(nil, http.StatusOK, nil)
		mockRepo.On("Delete", ctx, id).Return(fmt.Errorf("db connection lost"))

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, nil, ctx)
		code, err := services.Delete(id)

		assert.Error(t, err)
		assert.Equal(t, http.StatusInternalServerError, code)
		mockRepo.AssertExpectations(t)
	})
}
