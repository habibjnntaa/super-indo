package handler

import (
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/tools"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

type CategoryHandler struct {
	Service domain.CategoryService
	r       *gin.RouterGroup
}

func CategoryRoute(service domain.CategoryService, r *gin.RouterGroup) *CategoryHandler {
	h := &CategoryHandler{
		Service: service,
		r:       r,
	}
	v2 := h.r.Group("categories")

	v2.GET("", h.GetAll)
	v2.GET("/:id", h.GetDetail)
	v2.POST("", h.Create)
	v2.PATCH("/:id", h.Update)
	v2.DELETE("/:id", h.Delete)

	return h
}

var CategoryHandlerSet = wire.NewSet(CategoryRoute)

// @Tags Category
// @Summary Get All Categories
// @Description Get All Categories
// @Router /categories [get]
// @Accept json
// @Produce json
// @param limit query integer false "Limit of pagination"
// @param page query integer false "Page of pagination"
func (h *CategoryHandler) GetAll(c *gin.Context) {
	pagination, err := tools.Paginate(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	path := c.Request.RequestURI

	result, pagination, code, err := h.Service.GetAll(pagination, path)
	if err != nil {
		c.JSON(code, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(code, tools.Response{
		Status:  true,
		Message: "Success Get All Categories",
		Data:    result,
		Meta:    pagination,
	})
}

// @Tags Category
// @Summary Get Detail Category
// @Description Get Detail Category
// @Router /categories/{id} [get]
// @Accept json
// @Produce json
// @param id path string true "Category ID"
func (h *CategoryHandler) GetDetail(c *gin.Context) {
	categoryID, err := tools.ConvertStringToUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	data, code, err := h.Service.GetDetail(categoryID)
	if err != nil {
		c.JSON(code, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(code, tools.Response{
		Status:  true,
		Message: "Success Get Detail Category",
		Data:    data,
	})
}

// @Tags Category
// @Summary Create Category
// @Description Create Category
// @Router /categories [post]
// @Accept json
// @Produce json
// @Param request body domain.FormCategory true "Payload Body for Create Category [RAW]"
func (h *CategoryHandler) Create(c *gin.Context) {
	var form *domain.FormCategory
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	code, err := h.Service.Create(form)
	if err != nil {
		c.JSON(code, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(code, tools.Response{
		Status:  true,
		Message: "Success Create Category",
	})
}

// @Tags Category
// @Summary Update Category
// @Description Update Category
// @Router /categories/{id} [PATCH]
// @Accept json
// @Produce json
// @param id path string true "Category ID"
// @Param request body domain.FormCategory true "Payload Body for Create Category [RAW]"
func (h *CategoryHandler) Update(c *gin.Context) {
	var form *domain.FormCategory
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	categoryID, err := tools.ConvertStringToUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	form.ID = categoryID

	code, err := h.Service.Update(form)
	if err != nil {
		c.JSON(code, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(code, tools.Response{
		Status:  true,
		Message: "Success Update Category",
	})
}

// @Tags Category
// @Summary Delete Category
// @Description Delete Category
// @Router /categories/{id} [delete]
// @Accept json
// @Produce json
// @param id path string true "Category ID"
func (h *CategoryHandler) Delete(c *gin.Context) {
	categoryID, err := tools.ConvertStringToUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	code, err := h.Service.Delete(categoryID)
	if err != nil {
		c.JSON(code, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(code, tools.Response{
		Status:  true,
		Message: "Success Delete Category",
	})
}
