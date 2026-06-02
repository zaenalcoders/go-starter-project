package database

import (
	"database/sql"
	"log"
	"time"

	"go-crud-app/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect(cfg config.Config) *gorm.DB {
	var db *gorm.DB
	var err error
	for i := 0; i < 15; i++ {
		db, err = gorm.Open(mysql.Open(cfg.MySQLDSN()), &gorm.Config{})
		if err == nil {
			return db
		}
		log.Printf("DB not ready, retrying: %v", err)
		time.Sleep(2 * time.Second)
	}
	log.Fatal(err)
	return nil
}

func SQL(cfg config.Config) *sql.DB {
	db, err := sql.Open("mysql", cfg.MySQLDSN())
	if err != nil {
		log.Fatal(err)
	}
	for i := 0; i < 15; i++ {
		if err := db.Ping(); err == nil {
			return db
		}
		log.Printf("DB not ready, retrying")
		time.Sleep(2 * time.Second)
	}
	log.Fatal("failed to connect database")
	return nil
}
