package config

import (
	"fmt"
	"log"
	"os"

	"github.com/juanosma5-dotcom/go-tasks-api/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_SSLMODE"),
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("❌ Error al conectar a la base de datos:", err)
	} else {
		log.Println("✅ Conexión a la base de datos establecida")
	}

	// 👉 Crear tabla automáticamente si no existe
	DB.AutoMigrate(&models.Task{})

	log.Println("✅ Base de datos conectada y migrada")
}
