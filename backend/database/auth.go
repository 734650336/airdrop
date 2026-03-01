package database

import (
	"cbw-airdrop/backend/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func CreateAdmin(db *gorm.DB, username, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return db.Create(&models.Admin{Username: username, Password: hash}).Error
}

func GetAdminByUsername(db *gorm.DB, username string) (id int64, passwordHash string, err error) {
	var admin models.Admin
	err = db.Where("username = ?", username).First(&admin).Error
	if err != nil {
		return 0, "", err
	}
	return admin.ID, admin.Password, nil
}
