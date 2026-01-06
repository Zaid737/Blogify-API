package database

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/Zaid737/Blogify-API/internal/config"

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

	// Create tables if they don't exist
	if err := createTables(db); err != nil {
		log.Fatal("failed to create tables:", err)
	}

	return db
}

func createTables(db *sql.DB) error {
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		password VARCHAR(255) NOT NULL
	);`

	postTable := `
	CREATE TABLE IF NOT EXISTS posts (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		author_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`

	if _, err := db.Exec(userTable); err != nil {
		return err
	}

	if _, err := db.Exec(postTable); err != nil {
		return err
	}

	log.Println("database tables created successfully")
	return nil
}