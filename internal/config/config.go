package config

import(
	"log"
	"os"
	"github.com/joho/godotenv"

)

type Config struct {
	AppName string
	Env		string
	Port	string
	JWTSecret string
	
	DBHost		string
	DBPort		string
	DBUser		string
	DBPassword	string
	DBName		string
	DBSSLMode	string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file, using system env")
	}

	return &Config{
		AppName : os.Getenv("APP_NAME"),
		Env		: os.Getenv("ENV"),
		Port 	: os.Getenv("APP_PORT"),

		DBHost		: os.Getenv("DB_HOST"),
		DBPort		: os.Getenv("DB_PORT"),
		DBUser		: os.Getenv("DB_USER"),
		DBPassword	: os.Getenv("DB_PASSWORD"),
		DBName		: os.Getenv("DB_NAME"),
		DBSSLMode	: os.Getenv("DB_SSLMODE"),
	}
}