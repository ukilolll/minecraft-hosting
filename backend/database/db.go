package database

import (
	//"database/sql"
	//_ "github.com/lib/pq" //lol
	"fmt"
	"github/ukilolll/minecraft/pkg"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (

	psqlInfo = fmt.Sprintf("host=%v port=%v user=%v password=%v dbname=%v sslmode=disable",
	pkg.Env.DB_HOST ,pkg.Env.DB_PORT ,pkg.Env.DB_USERNAME ,pkg.Env.DB_PASSWORD ,pkg.Env.DB_NAME)

	DB *gorm.DB//best way
)

func Migrate(){
	DB.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`)

	err := DB.AutoMigrate(&Users{},&Containers{},&Services{},&Transition{},&Hosters{})
	if err != nil {
		log.Panic(err)
	}
}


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

	Migrate()
	return
}

// func BeginTransaction() (*Transaction, error) {
// 	tx, err := DB.Begin()
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &Transaction{Tx: tx, Conn: DB}, nil
// }

// func (t *Transaction) Commit() error {
// 	if err := t.Tx.Commit(); err != nil {
// 		return fmt.Errorf("failed to commit transaction: %w", err)
// 	}
// 	log.Println("Transaction committed successfully")
// 	return nil
// }

// func (t *Transaction) Rollback() error {
// 	if err := t.Tx.Rollback(); err != nil {
// 		return fmt.Errorf("failed to rollback transaction: %w", err)
// 	}
// 	log.Println("Transaction rolled back successfully")
// 	return nil
// }

// func (t *Transaction) Close() error{
// 	return t.Conn.Close()
// }

// type Transaction struct {
// 	Tx *gorm.DB
// }

// var (
// 	env = pkg.Env

// 	psqlInfo = fmt.Sprintf("host=%v port=%v user=%v password=%v dbname=%v sslmode=disable",
// 	env.DB_HOST ,env.DB_PORT ,env.DB_USERNAME ,env.DB_PASSWORD ,env.DB_NAME)
// 	DB = ConnectDB() 
// )

// // ConnectDB initializes the GORM DB instance and stores it in the global `DB` variable
// func ConnectDB() *gorm.DB  {
// 	db, err := gorm.Open(postgres.Open(psqlInfo), &gorm.Config{})
// 	if err != nil {
// 		log.Panic()
// 	}
// 	log.Println("GORM DB connection established.")

// 	return db
// }

// // BeginTransaction starts a GORM transaction
// func Migrate() error {
// 	if DB == nil {
// 		return fmt.Errorf("database not initialized")
// 	}
// 	err := DB.AutoMigrate(&Users{})
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }


// // BeginTransaction starts a GORM transaction
// func BeginTransaction() (*Transaction, error) {
// 	if DB == nil {
// 		return nil, fmt.Errorf("database not initialized")
// 	}
// 	tx := DB.Begin()
// 	if tx.Error != nil {
// 		return nil, tx.Error
// 	}
// 	return &Transaction{Tx: tx}, nil
// }

// func (t *Transaction) Commit() error {
// 	return t.Tx.Commit().Error
// }

// func (t *Transaction) Rollback() error {
// 	return t.Tx.Rollback().Error
// }

// func (t *Transaction) Close() error{
// 	sqlDB ,err :=t.Tx.DB()
// 	if err != nil {
// 		return err
// 	}
// 	return sqlDB.Close()
// }