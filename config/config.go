package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBServer string
	DBPort   string
	DBName   string
	GRPCPort string
}

func Load() Config {

	godotenv.Load()

	return Config{
		DBServer: os.Getenv("DB_SERVER"),
		DBPort:   os.Getenv("DB_PORT"),
		DBName:   os.Getenv("DB_NAME"),
		GRPCPort: os.Getenv("GRPC_PORT"),
	}
}