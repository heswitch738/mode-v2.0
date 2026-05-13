package logic

import (
	"mode-v2/service/menu/internal/model"
	"mode-v2/service/menu/internal/svc"

	"gorm.io/gorm"
)

type MenuLogic struct {
	svc *svc.ServiceContext
}

func NewMenuLogic(svc *svc.ServiceContext) *MenuLogic {
	return &MenuLogic{svc: svc}
}

// CreateDishReq 创建菜品请求
type CreateDishReq struct {
	CategoryID  int64              `json:"category_id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Image       string             `json:"image"`
	BasePrice   float64            `json:"base_price"`
	DishType    int8               `json:"dish_type"`
	TimeLimit   string             `json:"time_limit"`
	Sort        int                `json:"sort"`
	Specs       []CreateSpecReq    `json:"specs"`
	Extras      []CreateExtraReq   `json:"extras"`
	ComboItems  []CreateComboReq   `json:"combo_items"`
}

type CreateSpecReq struct {
	Name      string  `json:"name"`
	PriceDiff float64 `json:"price_diff"`
}

type CreateExtraReq struct {
	Name      string  `json:"name"`
	PriceDiff float64 `json:"price_diff"`
}

type CreateComboReq struct {
	DishID   int64 `json:"dish_id"`
	Quantity int   `json:"quantity"`
}

// UpdateDishReq 更新菜品请求
type UpdateDishReq struct {
	CategoryID  *int64             `json:"category_id"`
	Name        *string            `json:"name"`
	Description *string            `json:"description"`
	Image       *string            `json:"image"`
	BasePrice   *float64           `json:"base_price"`
	Status      *int8              `json:"status"`
	DishType    *int8              `json:"dish_type"`
	TimeLimit   *string            `json:"time_limit"`
	Sort        *int               `json:"sort"`
	Specs       []CreateSpecReq    `json:"specs"`
	Extras      []CreateExtraReq   `json:"extras"`
	ComboItems  []CreateComboReq   `json:"combo_items"`
}

// 分类相关

func (l *MenuLogic) ListCategories(shopID int64) ([]model.Category, error) {
	var categories []model.Category
	err := l.svc.DB.Where("shop_id = ? AND status = 1", shopID).Order("sort ASC, id ASC").Find(&categories).Error
	return categories, err
}

func (l *MenuLogic) CreateCategory(shopID int64, name, icon string, sort int) (*model.Category, error) {
	category := &model.Category{
		ShopID: shopID,
		Name:   name,
		Icon:   icon,
		Sort:   sort,
		Status: 1,
	}
	err := l.svc.DB.Create(category).Error
	return category, err
}

func (l *MenuLogic) UpdateCategory(id int64, name, icon string, sort int, status *int8) error {
	updates := map[string]interface{}{}
	if name != "" {
		updates["name"] = name
	}
	if icon != "" {
		updates["icon"] = icon
	}
	if sort > 0 {
		updates["sort"] = sort
	}
	if status != nil {
		updates["status"] = *status
	}
	return l.svc.DB.Model(&model.Category{}).Where("id = ?", id).Updates(updates).Error
}

func (l *MenuLogic) DeleteCategory(id int64) error {
	return l.svc.DB.Delete(&model.Category{}, id).Error
}

// 菜品相关

func (l *MenuLogic) ListDishes(shopID, categoryID int64, status int8, page, pageSize int) ([]model.Dish, int64, error) {
	var dishes []model.Dish
	var total int64

	query := l.svc.DB.Model(&model.Dish{}).Where("shop_id = ?", shopID)
	if categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}
	if status > 0 {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)

	err := query.
		Preload("Category").
		Preload("Specs").
		Preload("Extras").
		Order("sort ASC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&dishes).Error

	return dishes, total, err
}

func (l *MenuLogic) GetDish(id int64) (*model.Dish, error) {
	var dish model.Dish
	err := l.svc.DB.
		Preload("Category").
		Preload("Specs").
		Preload("Extras").
		Preload("ComboItems").
		Preload("ComboItems.Dish").
		First(&dish, id).Error
	return &dish, err
}

func (l *MenuLogic) CreateDish(shopID int64, req *CreateDishReq) (*model.Dish, error) {
	timeLimit := req.TimeLimit
	if timeLimit == "" {
		timeLimit = "{}"
	}
	dish := &model.Dish{
		ShopID:      shopID,
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Description: req.Description,
		Image:       req.Image,
		BasePrice:   req.BasePrice,
		DishType:    req.DishType,
		TimeLimit:   timeLimit,
		Sort:        req.Sort,
		Status:      1,
	}

	err := l.svc.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(dish).Error; err != nil {
			return err
		}

		// 创建规格
		for _, s := range req.Specs {
			spec := &model.DishSpec{
				DishID:    dish.ID,
				Name:      s.Name,
				PriceDiff: s.PriceDiff,
			}
			if err := tx.Create(spec).Error; err != nil {
				return err
			}
		}

		// 创建加料
		for _, e := range req.Extras {
			extra := &model.DishExtra{
				DishID:    dish.ID,
				Name:      e.Name,
				PriceDiff: e.PriceDiff,
			}
			if err := tx.Create(extra).Error; err != nil {
				return err
			}
		}

		// 创建套餐关联
		for _, c := range req.ComboItems {
			combo := &model.ComboItem{
				ComboID:  dish.ID,
				DishID:   c.DishID,
				Quantity: c.Quantity,
			}
			if err := tx.Create(combo).Error; err != nil {
				return err
			}
		}

		return nil
	})

	return dish, err
}

func (l *MenuLogic) UpdateDish(id int64, req *UpdateDishReq) error {
	updates := map[string]interface{}{}
	if req.CategoryID != nil {
		updates["category_id"] = *req.CategoryID
	}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Image != nil {
		updates["image"] = *req.Image
	}
	if req.BasePrice != nil {
		updates["base_price"] = *req.BasePrice
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.DishType != nil {
		updates["dish_type"] = *req.DishType
	}
	if req.TimeLimit != nil {
		tl := *req.TimeLimit
		if tl == "" {
			tl = "{}"
		}
		updates["time_limit"] = tl
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}

	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&model.Dish{}).Where("id = ?", id).Updates(updates).Error; err != nil {
				return err
			}
		}

		// 更新规格
		if req.Specs != nil {
			tx.Where("dish_id = ?", id).Delete(&model.DishSpec{})
			for _, s := range req.Specs {
				tx.Create(&model.DishSpec{DishID: id, Name: s.Name, PriceDiff: s.PriceDiff})
			}
		}

		// 更新加料
		if req.Extras != nil {
			tx.Where("dish_id = ?", id).Delete(&model.DishExtra{})
			for _, e := range req.Extras {
				tx.Create(&model.DishExtra{DishID: id, Name: e.Name, PriceDiff: e.PriceDiff})
			}
		}

		// 更新套餐
		if req.ComboItems != nil {
			tx.Where("combo_id = ?", id).Delete(&model.ComboItem{})
			for _, c := range req.ComboItems {
				tx.Create(&model.ComboItem{ComboID: id, DishID: c.DishID, Quantity: c.Quantity})
			}
		}

		return nil
	})
}

func (l *MenuLogic) DeleteDish(id int64) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("dish_id = ?", id).Delete(&model.DishSpec{})
		tx.Where("dish_id = ?", id).Delete(&model.DishExtra{})
		tx.Where("combo_id = ?", id).Delete(&model.ComboItem{})
		return tx.Delete(&model.Dish{}, id).Error
	})
}
