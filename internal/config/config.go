package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() error {
	if err := godotenv.Load(); err != nil {
		return err
	}
	return nil
}

func DbUrl() string {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Panicln("URL DB is not found")
	}
	return url
}
