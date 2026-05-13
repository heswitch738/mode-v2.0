package svc

import (
	"mode-v2/service/inventory/internal/config"
	"mode-v2/service/inventory/internal/model"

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

	db.AutoMigrate(
		&model.Ingredient{},
		&model.Stock{},
		&model.DishIngredient{},
		&model.StockLog{},
		&model.PurchaseOrder{},
		&model.PurchaseOrderItem{},
		&model.Expense{},
	)

	return &ServiceContext{
		Config: c,
		DB:     db,
	}
}
