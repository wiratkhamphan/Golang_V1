package database

import (
	"context"
	"database/sql"
	"fmt"
	"golang/config"
	"log"
	"time"

	_ "github.com/sijms/go-ora/v2"
)

var DB *sql.DB

func InitDB() (*sql.DB, error) {
	connStr := config.GetConnectionString()

	log.Println("[INFO] Connecting to Oracle Database...")
	log.Printf("[INFO] Host: %s:%s", config.AppConfig.DBHost, config.AppConfig.DBPort)

	db, err := sql.Open("oracle", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Set connection pool settings for cloud database
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(3)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	// Test connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	DB = db
	log.Println("[INFO] ✅ Database connected successfully")
	log.Printf("[INFO] Connected to: %s", config.AppConfig.DBService)
	return db, nil
}

func CloseDB() error {
	if DB != nil {
		log.Println("[INFO] Closing database connection...")
		return DB.Close()
	}
	return nil
}
