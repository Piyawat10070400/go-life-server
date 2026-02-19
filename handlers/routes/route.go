package routes

import (
	"fmt"
	// "net/http"
	"time"

	"go-life-server/config"
	"go-life-server/models"

	"github.com/gin-gonic/gin"
)

func StartReminder(c *gin.Context) {

	if models.Reminder.Running {
		c.JSON(400, gin.H{"message": "already running"})
		return
	}

	models.Reminder.Running = true

	go reminderLoop()

	c.JSON(200, gin.H{"message": "reminder started"})
}

func reminderLoop() {
	ticker := time.NewTicker(1 * time.Minute)

	for {
		select {
		case <-ticker.C:
			var last models.DrinkLog

			config.DB.Order("drink_time desc").First(&last)

			if time.Since(last.DrinkTime) > 1*time.Minute {
				fmt.Println("💧 Go drink water!")
			}

		case <-models.Reminder.StopChan:
			ticker.Stop()
			fmt.Println("🛑 reminder stopped")
			return
		}
	}
}

func StopReminder(c *gin.Context) {

	if !models.Reminder.Running {
		c.JSON(400, gin.H{"message": "not running"})
		return
	}

	models.Reminder.StopChan <- true
	models.Reminder.Running = false

	c.JSON(200, gin.H{"message": "reminder stopped"})
}

func GetLogs(c *gin.Context) {
	c.JSON(200, gin.H{
		"res": "log",
	})
}
