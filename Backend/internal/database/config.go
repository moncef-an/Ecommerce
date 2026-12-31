package database

import (
	"database/sql"
	"time"

	"github.com/pressly/goose/v3"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	db    *gorm.DB
	sqlDB *sql.DB
)

func Connect(dsn string) error {
	connection, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	sDB, err := connection.DB()
	if err != nil {
		return err
	}

	sDB.SetMaxOpenConns(100)
	sDB.SetMaxIdleConns(25)
	sDB.SetConnMaxLifetime(time.Hour)
	sDB.SetConnMaxIdleTime(10 * time.Minute)

	if err := goose.SetDialect("mysql"); err != nil {
		return err
	}
	if err := goose.Up(sDB, "./migration"); err != nil {
		return err
	}

	db = connection
	sqlDB = sDB
	return nil
}

func GetDB() *gorm.DB {
	return db
}

func GetSQLDB() *sql.DB {
	return sqlDB
}
