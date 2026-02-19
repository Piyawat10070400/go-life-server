package config

import (
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	// dsn := "root:1234@tcp(127.0.0.1:3307)/life_db?charset=utf8mb4&parseTime=True&loc=Local"

	dsn := os.Getenv("MYSQL_URL")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("cannot connect database")
	}

	DB = db
}
