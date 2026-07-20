package database

import (
	"fmt"
	"megate/internal/domain"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func New(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if err := db.AutoMigrate(
		&domain.SystemSetting{},
		&domain.Group{},
		&domain.IdentityBinding{},
		&domain.ForwardRule{},
		&domain.AclRule{},
		&domain.AuditLog{},
		&domain.Admin{},
	); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}

	var count int64
	db.Model(&domain.Admin{}).Count(&count)
	if count == 0 {
		if err := db.Create(&domain.Admin{
			Username: "admin",
			Password: "$2b$10$dAr7TB9OIR/uYYyPrB3ovelwMoz5Sa.bIf.W7ob12V4KKD1yVy82u",
			Email:    "admin@example.com",
			Role:     "admin",
		}).Error; err != nil {
			return nil, fmt.Errorf("seed admin: %w", err)
		}
	}

	return db, nil
}
