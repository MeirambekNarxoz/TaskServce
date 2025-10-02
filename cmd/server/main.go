package main

import (
	"doctest/internal/config"
	"doctest/internal/models"
	"doctest/internal/routes"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("❌ Ошибка загрузки конфигурации: %v", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Не удалось подключиться к базе данных: %v", err)
	}

	if err := db.AutoMigrate(&models.Task{}); err != nil {
		log.Fatalf("❌ Не удалось выполнить миграцию базы данных: %v", err)
	}

	r := gin.Default()
	r.SetTrustedProxies([]string{"127.0.0.1"})

	routes.SetupTaskRoutes(r, db, cfg)

	fmt.Println("✅ Все соединения успешно установлены")
	fmt.Printf("🚀 Сервер запущен на порту :%s\n", cfg.Port)

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("❌ Не удалось запустить сервер: %v", err)
	}
}
