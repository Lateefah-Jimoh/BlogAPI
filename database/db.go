package database

import (
	"blogAPI/models"
	"log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Db *gorm.DB

func InitDB() {
	//You have to create a databse first in PostgreSQL before using it
	connStr := "user=postgres host=localhost dbname=blog sslmode=disable password=password port=5432"

	var err error

	Db, err = gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	//AutoMigrate function helps to change a struct(object) to map in table (Migrate the tables)
	err = Db.AutoMigrate(&models.User{}, &models.Post{})
	if err != nil {
		log.Fatal("error migrating table", err)
	}
}
