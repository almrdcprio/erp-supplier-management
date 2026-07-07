package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"supplier-management/internal/model"
	"supplier-management/internal/service"

	"github.com/gin-gonic/gin"
)

type SupplierHandler struct {
	service service.SupplierService
}

func NewSupplierHandler(service service.SupplierService) *SupplierHandler {
	return &SupplierHandler{
		service: service,
	}

}

func (h *SupplierHandler) GetAll(c *gin.Context) {
	search := c.DefaultQuery("search", "")
	status := c.DefaultQuery("status", "")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	data, total, err := h.service.GetAll(search, status, page, limit)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Success",
		"data":    data,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

func (h *SupplierHandler) GetByID(c *gin.Context) {
	var id uint

	_, err := fmt.Sscan(c.Param("id"), &id)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid supplier id",
		})

		return
	}

	data, err := h.service.GetByID(id)

	if err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Supplier not found",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}

func (h *SupplierHandler) Create(c *gin.Context) {
	var req model.SupplierRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	err := h.service.CreateFull(&req)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Supplier created successfully",
	})
}

func (h *SupplierHandler) Update(c *gin.Context) {

	var id uint

	fmt.Sscan(c.Param("id"), &id)

	var req model.SupplierRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(400, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return

	}

	err := h.service.UpdateFull(id, &req)

	if err != nil {

		c.JSON(500, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return

	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Supplier updated successfully",
	})

}

func (h *SupplierHandler) Delete(c *gin.Context) {

	var id uint

	fmt.Sscan(c.Param("id"), &id)

	err := h.service.Delete(id)

	if err != nil {

		c.JSON(500, gin.H{
			"success": false,
			"message": err.Error(),
		})

		return

	}

	c.JSON(200, gin.H{
		"success": true,
		"message": "Supplier deleted successfully",
	})

}

func (h *SupplierHandler) Dashboard(c *gin.Context) {

	data, err := h.service.Dashboard()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}
