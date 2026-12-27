package main

import (
	"fmt"
	"time"

	"github.com/amitab-dev/imagica/internals/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func (app *App) connectPG(connectionString string) error {
	gormDB, gormConnErr := gorm.Open(postgres.Open(connectionString), &gorm.Config{})
	if gormConnErr != nil {
		return fmt.Errorf("gorm connection error: %v", gormConnErr)
	}
	logger.Info("application connectd with database")

	// since application is connected with DB just run the migrations
	if err := gormDB.AutoMigrate(&Admin{}); err != nil {
		fmt.Printf("Error %v", err)
	}
	logger.Info("database migrations completed")

	// Extracts the underlying *sql.DB connection pool from gorm
	sqlDB, sqlConnErr := gormDB.DB()
	if sqlConnErr != nil {
		return fmt.Errorf("sql connection error: %v", sqlConnErr)
	}

	// Configure sql DB connection
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	app.db = sqlDB

	// function responsible for closing the connection with the db
	defer func() {
		if err := sqlDB.Close(); err != nil {
			logger.Warn(fmt.Sprintf("error while closing connection with db, %v", err))
		}
	}()

	return nil
}
