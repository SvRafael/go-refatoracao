package config

import (
	"log"
	"myapi/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Database *gorm.DB

func ConnectDatabase() {
	// Conexão com o Postgres (usando host "db" pois o docker-compose cria essa rede)
	dsn := "host=db user=postgres password=postgres dbname=postgres port=5432 sslmode=disable TimeZone=UTC"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Erro ao conectar com o BD: %v", err)
	}
	Database = db

	// AutoMigrate para criar/ajustar tabelas
	Database.AutoMigrate(&models.Iten{})
	Database.AutoMigrate(&models.Categoria{})
}
