package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port   string
	AppEnv string
}

func Load() *Config {
	if err:=godotenv.Load(); err!=nil{
		log.Println("No .env file found, using system env vars")
	}
	return &Config{
		Port: getEnv("PORT","8080"),
		AppEnv: getEnv("APP_ENV","development"),
	}
}

func getEnv(key, fallback string) string{
	if value:= os.Getenv(key);value!=""{
		return value;
	}
	return fallback
}