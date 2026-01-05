package database

import (
	"database/sql"
	"fmt"
	"log"

	"gin3/internal/config"

	_ "github.com/lib/pq"
)

func Connect(cfg *config.Config) *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
	cfg.DBHost,
	cfg.DBPort,
	cfg.DBUser,
	cfg.DBPassword,
	cfg.DBName,
	cfg.DBSSLMode,
	)

	db,err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("failed to open database:",err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("failed to connectdatabase:", err)
	}
	log.Println("connected to database")
	return db
}