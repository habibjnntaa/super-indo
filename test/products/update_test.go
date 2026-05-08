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
)

func TestUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	productID := uuid.New()
	categoryID := uuid.New()

	data := &domain.FormProduct{
		ID:           productID,
		CategoryID:   categoryID.String(),
		Name:         "testing category name",
		Price:        1000,
		CategoryUUID: categoryID,
	}

	t.Run("Success Update Product", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, data.ID).Return(&domain.Products{ID: productID}, http.StatusOK, nil)
		mockRepoCategory.On("GetDetail", ctx, data.CategoryUUID).Return(&domain.Category{}, http.StatusOK, nil)
		mockRepo.On("Update", ctx, data).Return(nil)

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, nil, ctx)
		code, err := services.Update(data)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Error Update Product - ID not found", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, data.ID).Return(nil, http.StatusNotFound, fmt.Errorf("product not found"))

		// Service
		services := service.NewProductServices(mockRepo, nil, nil, ctx)
		code, err := services.Update(data)

		assert.Error(t, err)
		assert.Equal(t, http.StatusNotFound, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Error Update Product - Category not found", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)
		mockRepoCategory := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, data.ID).Return(&domain.Products{ID: productID}, http.StatusOK, nil)
		mockRepoCategory.On("GetDetail", ctx, data.CategoryUUID).Return(nil, http.StatusNotFound, fmt.Errorf("category not found"))

		// Service
		services := service.NewProductServices(mockRepo, mockRepoCategory, nil, ctx)
		code, err := services.Update(data)

		assert.Error(t, err)
		assert.Equal(t, http.StatusNotFound, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Update Product - Database Error", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, data.ID).Return(nil, http.StatusInternalServerError, fmt.Errorf("db connection lost"))

		// Service
		services := service.NewProductServices(mockRepo, nil, nil, ctx)
		code, err := services.Update(data)

		assert.Error(t, err)
		assert.Equal(t, http.StatusInternalServerError, code)
		mockRepo.AssertExpectations(t)
	})
}
