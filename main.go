package main

import (
	"awesomeProject/database"
	"awesomeProject/routes"
	"log"
)

func main() {
	// راه‌اندازی پایگاه داده
	database.InitDatabase()
	
	// تنظیم route ها
	router := routes.SetupRoutes()
	
	// شروع سرور
	log.Println("سرور در حال راه‌اندازی روی پورت 8080...")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("خطا در راه‌اندازی سرور:", err)
	}
}