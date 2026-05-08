package handler

import (
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/tools"

	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

type ProductHandler struct {
	Service domain.ProductService
	r       *gin.RouterGroup
}

func ProductRoute(service domain.ProductService, r *gin.RouterGroup) *ProductHandler {
	h := &ProductHandler{
		Service: service,
		r:       r,
	}
	v2 := h.r.Group("products")

	v2.GET("", h.GetAll)
	v2.GET("/:id", h.GetDetail)
	v2.POST("", h.Create)
	v2.PUT("/:id", h.Update)
	v2.DELETE("/:id", h.Delete)

	return h
}

var ProductHandlerSet = wire.NewSet(ProductRoute)

// @Tags Product
// @Summary Get All Products
// @Description Get All Products
// @Router /products [get]
// @Accept json
// @Produce json
// @Param filter query domain.FilterProduct false "filter data for product"
// @param limit query integer false "Limit of pagination"
// @param page query integer false "Page of pagination"
func (h *ProductHandler) GetAll(c *gin.Context) {
	pagination, err := tools.Paginate(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	filter := new(domain.FilterProduct)
	err = c.ShouldBindQuery(filter)
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	path := c.Request.RequestURI

	result, pagination, code, err := h.Service.GetAll(filter, pagination, path)
	if err != nil {
		c.JSON(code, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(code, tools.Response{
		Status:  true,
		Message: "Success Get All Products",
		Data:    result,
		Meta:    pagination,
	})
}

// @Tags Product
// @Summary Get Detail Product
// @Description Get Detail Product
// @Router /products/{id} [get]
// @Accept json
// @Produce json
// @param id path string true "Product ID"
func (h *ProductHandler) GetDetail(c *gin.Context) {
	productID, err := tools.ConvertStringToUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	data, code, err := h.Service.GetDetail(productID)
	if err != nil {
		c.JSON(code, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(code, tools.Response{
		Status:  true,
		Message: "Success Get Detail Product",
		Data:    data,
	})
}

// @Tags Product
// @Summary Create Product
// @Description Create Product
// @Router /products [post]
// @Accept json
// @Produce json
// @Param request body domain.FormProduct true "Payload Body for Create Product [RAW]"
func (h *ProductHandler) Create(c *gin.Context) {
	var form *domain.FormProduct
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
		Message: "Success Create Product",
	})
}

// @Tags Product
// @Summary Update Product
// @Description Update Product
// @Router /products/{id} [put]
// @Accept json
// @Produce json
// @param id path string true "Product ID"
// @Param request body domain.FormProduct true "Payload Body for Create Product [RAW]"
func (h *ProductHandler) Update(c *gin.Context) {
	var form *domain.FormProduct
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	productID, err := tools.ConvertStringToUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	form.ID = productID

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
		Message: "Success Update Product",
	})
}

// @Tags Product
// @Summary Delete Product
// @Description Delete Product
// @Router /products/{id} [delete]
// @Accept json
// @Produce json
// @param id path string true "Product ID"
func (h *ProductHandler) Delete(c *gin.Context) {
	productID, err := tools.ConvertStringToUUID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	code, err := h.Service.Delete(productID)
	if err != nil {
		c.JSON(code, tools.Response{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	c.JSON(code, tools.Response{
		Status:  true,
		Message: "Success Delete Product",
	})
}
