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

func TestGetDetail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	id := uuid.New()

	t.Run("Success Get Detail Product", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, id).Return(nil, http.StatusOK, nil)

		// Service
		services := service.NewProductServices(mockRepo, nil, nil, ctx)
		_, code, err := services.GetDetail(id)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Get Detail Product - Not Found", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, id).Return(nil, http.StatusNotFound, fmt.Errorf("product not found"))

		// Service
		services := service.NewProductServices(mockRepo, nil, nil, ctx)
		_, code, err := services.GetDetail(id)

		assert.Error(t, err)
		assert.Equal(t, http.StatusNotFound, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Get Detail Product - Database Error", func(t *testing.T) {
		mockRepo := new(mocks.ProductRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, id).Return(nil, http.StatusInternalServerError, fmt.Errorf("db connection lost"))

		// Service
		services := service.NewProductServices(mockRepo, nil, nil, ctx)
		_, code, err := services.GetDetail(id)

		assert.Error(t, err)
		assert.Equal(t, http.StatusInternalServerError, code)
		mockRepo.AssertExpectations(t)
	})
}
