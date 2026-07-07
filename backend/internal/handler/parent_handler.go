package handler

import (
	"net/http"

	"supplier-management/internal/service"

	"github.com/gin-gonic/gin"
)

type ParentHandler struct {
	service service.ParentService
}

func NewParentHandler(service service.ParentService) *ParentHandler {
	return &ParentHandler{
		service: service,
	}
}

func (h *ParentHandler) GetGroups(c *gin.Context) {

	data, err := h.service.GetGroups()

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

func (h *ParentHandler) GetMaterials(c *gin.Context) {

	data, err := h.service.GetMaterials()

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
