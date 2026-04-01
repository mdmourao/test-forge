package models

import (
	"fmt"
	"log"

	"github.com/test-forge/test-forge/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB connects to PostgreSQL and runs auto-migration.
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Connected to PostgreSQL")

	// Auto-migrate all models
	err = db.AutoMigrate(
		&User{},
		&Assignment{},
		&Submission{},
		&ProjectGroup{},
		&GroupMember{},
		&SubmissionReport{},
		&TestReport{},
		&BuildLog{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to auto-migrate: %w", err)
	}

	log.Println("Database migration complete")
	return db, nil
}
