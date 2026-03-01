package database

import (
	"log"

	"cbw-airdrop/backend/config"
	"cbw-airdrop/backend/models"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Init(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch cfg.DBType {
	case "mysql":
		dialector = mysql.Open(cfg.DSN())
	default:
		dialector = sqlite.Open(cfg.DSN())
	}
	db, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		return nil, err
	}
	sqlDB, _ := db.DB()
	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		return nil, err
	}
	log.Println("Database initialized (" + cfg.DBType + ")")
	return db, nil
}

func migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&models.Admin{},
		&models.Campaign{},
		&models.Whitelist{},
		&models.Claim{},
	); err != nil {
		return err
	}
	// 默认管理员 admin / admin123
	var count int64
	db.Model(&models.Admin{}).Count(&count)
	if count == 0 {
		hashed, _ := hashPassword("admin123")
		db.Create(&models.Admin{Username: "admin", Password: hashed})
	}
	return nil
}
