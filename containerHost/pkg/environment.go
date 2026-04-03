package pkg

import (
	"log"
	"os"
	"reflect"

	"github.com/joho/godotenv"
)

var(
	Env = loadEnv()
)

type env struct{
	HTTP_PORT string
	GRPC_PORT string

	ORIGIN string

	MAX_CPU string
	MAX_MEMORY string
	MAX_SERVER string
	SERVER_NAME string

	DB_HOST string
	DB_PORT string
	DB_USERNAME string
	DB_PASSWORD string
	DB_NAME string

	DIRPATH  string
	BOARD_DOMAIN string
	GRPC_SECRET string
	JWT_SECRET string
	API_KEY string
}

func loadEnv() *env {
	err := godotenv.Load(".env")
	if err != nil{
		log.Println("Error load .env file")
	}

	env := &env{
		os.Getenv("HTTP_PORT"),
		os.Getenv("GRPC_PORT"),

		os.Getenv("ORIGIN"),

		os.Getenv("MAX_CPU"),
		os.Getenv("MAX_MEMORY"),
		os.Getenv("MAX_SERVER"),
		os.Getenv("SERVER_NAME"),

		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USERNAME"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),

		os.Getenv("DIRPATH"),
		os.Getenv("BOARD_DOMAIN"),
		os.Getenv("GRPC_SECRET"),
		os.Getenv("JWT_SECRET"),
		os.Getenv("API_KEY"),
	}

	v := reflect.ValueOf(*env)
	typeOfEnv := v.Type()

	flag := true
	for i := 0; i < v.NumField(); i++ {
		if v.Field(i).Interface() == "" {
			log.Printf("environment variable for %s is not set\n", typeOfEnv.Field(i).Name)
			flag= false
		}
	}
	if flag {
		log.Println("all environments have be load!")
	}

	return env
}
