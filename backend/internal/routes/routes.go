package routes

import (
	"supplier-management/internal/handler"
	"supplier-management/internal/repository"
	"supplier-management/internal/service"

	"github.com/gin-gonic/gin"
)

func Setup(router *gin.Engine) {

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Supplier Management API is Running",
		})
	})

	supplierRepo := repository.NewSupplierRepository()
	supplierService := service.NewSupplierService(supplierRepo)
	supplierHandler := handler.NewSupplierHandler(supplierService)

	parentRepo := repository.NewParentRepository()
	parentService := service.NewParentService(parentRepo)
	parentHandler := handler.NewParentHandler(parentService)

	api := router.Group("/api")
	{
		api.GET("/dashboard", supplierHandler.Dashboard)

		api.GET("/suppliers", supplierHandler.GetAll)
		api.GET("/suppliers/:id", supplierHandler.GetByID)
		api.POST("/suppliers", supplierHandler.Create)
		api.PUT("/suppliers/:id", supplierHandler.Update)
		api.DELETE("/suppliers/:id", supplierHandler.Delete)

		api.GET("/parent/groups", parentHandler.GetGroups)
		api.GET("/parent/materials", parentHandler.GetMaterials)
	}

}
