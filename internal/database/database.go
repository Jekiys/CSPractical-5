package database

import (
	"log"
	"net/url"
	"os"

	"cspractical-5/internal/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword("postgres", os.Getenv("DB_PASSWORD")),
		Host:     "localhost:5432",
		Path:     "/incident",
		RawQuery: "sslmode=disable",
	}

	db, err := gorm.Open(postgres.Open(dsn.String()), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	if err := sqlDB.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to PostgreSQL")

	if err := db.AutoMigrate(&domain.Incident{}); err != nil {
		log.Fatal(err)
	}

	log.Println("Migration completed")

	return db
}
