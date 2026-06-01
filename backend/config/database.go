package config

import (
	"log"

	"dreamtower/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB holds all database connection instances.
var DB struct {
	Loby  *gorm.DB
	Late  *gorm.DB
	Admin *gorm.DB
}

// ConnectDatabases initializes all database connections and runs migrations.
func ConnectDatabases() {
	DB.Loby = connectDB(App.LobyDB, "loby_db")
	DB.Late = connectDB(App.LateDB, "late_db")
	DB.Admin = connectDB(App.AdminDB, "admin_db")

	// Run auto-migration only on loby_db (auth tables)
	runMigrations(DB.Loby)

	log.Println("[DB] All database connections established")
}

// connectDB opens a single GORM MySQL connection.
func connectDB(cfg DBConfig, name string) *gorm.DB {
	logLevel := logger.Silent
	if App.AppEnv == "development" {
		logLevel = logger.Info
	}

	db, err := gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		log.Fatalf("[DB] Failed to connect to %s: %v", name, err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("[DB] Failed to get sql.DB for %s: %v", name, err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)

	log.Printf("[DB] Connected to %s", name)
	return db
}

// runMigrations runs GORM auto-migration for all auth-related models.
func runMigrations(db *gorm.DB) {
	err := db.AutoMigrate(
		&model.User{},
		&model.OAuthAccount{},
	)
	if err != nil {
		log.Fatalf("[DB] Migration failed: %v", err)
	}
	log.Println("[DB] Migrations completed for loby_db")
}
