package main

import (
	"log"

	"supplier-management/internal/config"
	"supplier-management/internal/database"
	"supplier-management/internal/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {

	cfg := config.LoadConfig()

	database.Connect(cfg)

	database.AutoMigrate()

	router := gin.Default()
	router.Use(cors.Default())
	routes.Setup(router)
	router.Run(":" + cfg.Port)

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Supplier Management API",
		})
	})

	log.Println("API running on :" + cfg.Port)

	router.Run(":" + cfg.Port)
}
