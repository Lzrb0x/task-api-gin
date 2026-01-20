package config

import (
	"os"

	"github.com/joho/godotenv"
)

type envConfig struct {
	Port   string
	DbPath string
}

var Config envConfig

func (e *envConfig) LoadConfig() {

	err := godotenv.Load()
	if err != nil {
		panic("Error to loading .env file")
	}

	portValue, ok := os.LookupEnv("APP_PORT")
	if !ok {
		panic("Error to loading APP_PORT from .env file")
	}
	dbPathValue, ok := os.LookupEnv("DB_PATH")
	if !ok {
		panic("Error to loading DB_PATH from .env file")
	}

	e.Port = portValue
	e.DbPath = dbPathValue
}

func init() {
	Config.LoadConfig()
}
