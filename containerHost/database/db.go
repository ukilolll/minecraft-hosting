package database

import (
	//"database/sql"
	//_ "github.com/lib/pq" //lol
	"fmt"
	"log"
	"os"
	"time"
	"github.com/ukilolll/hoster/pkg"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

)

var (
	DB *gorm.DB//best way
)

func InitDB() {
	dsn := fmt.Sprintf(
		"host=%v port=%v user=%v password=%v dbname=%v sslmode=disable",
		pkg.Env.DB_HOST,
		pkg.Env.DB_PORT,
		pkg.Env.DB_USERNAME,
		pkg.Env.DB_PASSWORD,
		pkg.Env.DB_NAME,
	)

	newLogger := logger.New(
	log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
	logger.Config{
		SlowThreshold:              time.Second,   // Slow SQL threshold
		LogLevel:                   logger.Error, // Log level
		// IgnoreRecordNotFoundError: true,           // Ignore ErrRecordNotFound error for logger
		// ParameterizedQueries:      true,           // Don't include params in the SQL log
		Colorful:                  true,          // Disable color
	},
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		log.Panicf("failed to connect to database: %v\n", err)
	}
	log.Println("Database successfully connected")

}
