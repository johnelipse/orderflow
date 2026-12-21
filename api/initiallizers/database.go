package initiallizers

import (
	"fmt"
	"github/johnelipse/orderflow/config"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectionFunction(con *config.Config) {
	var err error

	//   dbUrl := fmt.Sprintf("host=%s user=%s password=%s dbname=%s ")
	dbUrl := con.Databaseurl

	DB, err = gorm.Open(postgres.Open(dbUrl), &gorm.Config{})
	if err != nil {
		log.Fatal("Connection failed please try again", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("Failed to get database instance: ", err)
	}

	// Ping the database
	err = sqlDB.Ping()
	if err != nil {
		log.Fatal("Database ping failed: ", err)
	}

	fmt.Println("Successfully connected to database!")
}
