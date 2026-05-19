package config

import (
	"log"

	"gorm.io/gorm"
)

var DB *gorm.DB

func InitConfig() error {
	db, err := InitMySQL()
	if err != nil {
		log.Fatal(err)
	}
	DB = db
	return nil
}
