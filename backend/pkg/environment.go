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
	HOST string
	PORT string

	ORIGIN string

	OAUTHSTATE_STRING string
	OAUTH2_CLIENT_ID_GOOGLE string
	OAUTH2_CLIENT_SECRET_GOOGLE string
	OAUTH2_CLIENT_ID_LINE string
	OAUTH2_CLIENT_SECRET_LINE string
	OAUTH2_CLIENT_ID_DISCORD string
	OAUTH2_CLIENT_SECRET_DISCORD string

	OMISE_PUBLIC_KEY string
	OMISE_PRIVATE_KEY string

	JWT_SECRET string
	GRPC_SECRET string
	API_KEY string

	DB_HOST string
	DB_PORT string
	DB_USERNAME string
	DB_PASSWORD string
	DB_NAME string

}

func loadEnv() *env {
	err := godotenv.Load(".env")
	if err != nil{
		log.Println("Error load .env file")
	}

	env := &env{
		os.Getenv("HOST"),
		os.Getenv("PORT"),

		os.Getenv("ORIGIN"),

		os.Getenv("OAUTHSTATE_STRING"),
		os.Getenv("OAUTH2_CLIENT_ID_GOOGLE"),
		os.Getenv("OAUTH2_CLIENT_SECRET_GOOGLE"),
		os.Getenv("OAUTH2_CLIENT_ID_LINE"),
		os.Getenv("OAUTH2_CLIENT_SECRET_LINE"),
		os.Getenv("OAUTH2_CLIENT_ID_DISCORD"),
		os.Getenv("OAUTH2_CLIENT_SECRET_DISCORD"),

		os.Getenv("OMISE_PUBLIC_KEY"),
		os.Getenv("OMISE_PRIVATE_KEY"),

		os.Getenv("JWT_SECRET"),
		os.Getenv("GRPC_SECRET"),
		os.Getenv("API_KEY"),

		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USERNAME"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),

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
