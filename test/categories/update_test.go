package categories_test

import (
	"context"
	"fmt"
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/service"
	"superindo/mocks"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	data := &domain.FormCategory{
		ID:        uuid.New(),
		Name:      "testing category name",
		UpdatedAt: time.Now().UTC(),
	}

	t.Run("Success Update Category", func(t *testing.T) {
		mockRepo := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, data.ID).Return(nil, http.StatusOK, nil)
		mockRepo.On("Update", ctx, data).Return(nil)

		// Service
		services := service.NewCategoryServices(mockRepo, nil, ctx)
		code, err := services.Update(data)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Error Update Category - ID not found", func(t *testing.T) {
		mockRepo := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, data.ID).Return(nil, http.StatusNotFound, fmt.Errorf("category not found"))

		// Service
		services := service.NewCategoryServices(mockRepo, nil, ctx)
		code, err := services.Update(data)

		assert.Error(t, err)
		assert.Equal(t, http.StatusNotFound, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Update Category - Database Error", func(t *testing.T) {
		mockRepo := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("GetDetail", ctx, data.ID).Return(nil, http.StatusInternalServerError, fmt.Errorf("db connection lost"))

		// Service
		services := service.NewCategoryServices(mockRepo, nil, ctx)
		code, err := services.Update(data)

		assert.Error(t, err)
		assert.Equal(t, http.StatusInternalServerError, code)
		mockRepo.AssertExpectations(t)
	})
}
