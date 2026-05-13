package svc

import (
	"mode-v2/service/menu/internal/config"
	"mode-v2/service/menu/internal/model"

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
		panic("failed to connect database: " + err.Error())
	}

	// 自动迁移
	db.AutoMigrate(
		&model.Category{},
		&model.Dish{},
		&model.DishSpec{},
		&model.DishExtra{},
		&model.ComboItem{},
	)

	return &ServiceContext{
		Config: c,
		DB:     db,
	}
}
