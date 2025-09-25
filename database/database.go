package database

import (
	"awesomeProject/models"
	"log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDatabase اتصال به پایگاه داده و اجرای migration ها
func InitDatabase() {
	var err error
	
	// اتصال به پایگاه داده SQLite
	DB, err = gorm.Open(sqlite.Open("users.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	
	if err != nil {
		log.Fatal("خطا در اتصال به پایگاه داده:", err)
	}
	
	// اجرای migration برای ایجاد جداول
	err = DB.AutoMigrate(&models.User{}, &models.Article{}, &models.Ticket{}, &models.TicketMessage{})
	if err != nil {
		log.Fatal("خطا در migration:", err)
	}
	
	log.Println("پایگاه داده با موفقیت راه‌اندازی شد")
}

// GetDB دریافت instance پایگاه داده
func GetDB() *gorm.DB {
	return DB
}
