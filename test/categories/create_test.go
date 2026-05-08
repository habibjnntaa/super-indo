package categories_test

import (
	"context"
	"fmt"
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/service"
	"superindo/mocks"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	data := &domain.FormCategory{
		Name: "testing category name",
	}

	t.Run("Success Create Category", func(t *testing.T) {
		mockRepo := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("Create", ctx, data).Return(nil)

		// Service
		services := service.NewCategoryServices(mockRepo, nil, ctx)
		code, err := services.Create(data)

		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Failed Create Category - Database Error", func(t *testing.T) {
		mockRepo := new(mocks.CategoryRepository)

		// Expectations
		mockRepo.On("Create", ctx, data).Return(fmt.Errorf("db connection lost"))

		// Service
		services := service.NewCategoryServices(mockRepo, nil, ctx)
		code, err := services.Create(data)

		assert.Error(t, err)
		assert.Equal(t, http.StatusInternalServerError, code)
		mockRepo.AssertExpectations(t)
	})
}
