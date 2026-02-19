package main

import (
	"go-life-server/config"
	"go-life-server/handlers/routes"
	"go-life-server/models"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()
	config.DB.AutoMigrate(&models.DrinkLog{})
	r := gin.Default()

	r.POST("/reminder/start", routes.StartReminder)
	r.POST("/reminder/stop", routes.StopReminder)
	r.GET("/reminder/logs", routes.GetLogs)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
