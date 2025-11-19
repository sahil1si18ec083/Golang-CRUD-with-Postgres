package config

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var db *gorm.DB

func Connect() {
	dsn := "host=localhost user=postgres password= dbname=bookdbnew port=5432 sslmode=disable TimeZone=Asia/Kolkata"
	d, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	db = d
}

func GetDB() *gorm.DB {
	return db

}
