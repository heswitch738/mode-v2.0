package svc

import (
	"log"
	"mode-v2/service/signage/internal/config"
	"mode-v2/service/signage/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	DB     *gorm.DB
}

func NewServiceContext(c config.Config) *ServiceContext {
	db, err := gorm.Open(mysql.Open(c.DB.DataSource), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	db.AutoMigrate(&model.Signage{}, &model.SignageSlide{})

	return &ServiceContext{
		Config: c,
		DB:     db,
	}
}
