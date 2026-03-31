package database

import (
	"fmt"
	"time"
	"zx-backend/config"
	"zx-backend/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

func InitMySQL(cfg *config.Config) error {
	// Connect without database to create it if needed
	dsnWithoutDB := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=True&loc=Local&timeout=10s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
	)

	tempDB, err := gorm.Open(mysql.Open(dsnWithoutDB), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to MySQL server: %w", err)
	}

	// Create database if not exists
	createDBSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", cfg.Database.DBName)
	if err := tempDB.Exec(createDBSQL).Error; err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}

	// Close temporary connection
	sqlDB, _ := tempDB.DB()
	sqlDB.Close()

	// Connect to the specific database
	db, err = gorm.Open(mysql.Open(cfg.GetDSN()), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err = db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime) * time.Second)
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.Database.ConnMaxIdleTime) * time.Second)

	// Auto migrate all tables
	if err := db.AutoMigrate(
		&model.User{},
		&model.SMSLoginCode{},
		&model.LoginLog{},
		&model.QAConversation{},
		&model.QAMessage{},
		&model.HistoryRecord{},
		&model.ReportCoreSummary{},
		&model.ReportDeepResearch{},
		&model.GenerationStage{},
		&model.MarketingOpportunityAnalysis{},
		&model.PainPoint{},
	); err != nil {
		return fmt.Errorf("failed to auto migrate tables: %w", err)
	}

	return nil
}

func GetDB() *gorm.DB {
	return db
}

func AutoMigrate(models ...interface{}) error {
	return db.AutoMigrate(models...)
}
