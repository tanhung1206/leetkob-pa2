package main

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"leetkob/internal/config"
	"leetkob/internal/model"
	"leetkob/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("startup config error: %v", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.ClassMember{}, &model.Lab{}, &model.ReviewItem{}); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}

	r := server.NewRouter(db, cfg.JWTSecret, time.Now)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
