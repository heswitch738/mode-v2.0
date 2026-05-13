package logic

import (
	"mode-v2/service/signage/internal/model"
	"mode-v2/service/signage/internal/svc"

	"gorm.io/gorm"
)

type SignageLogic struct {
	svc *svc.ServiceContext
}

func NewSignageLogic(svc *svc.ServiceContext) *SignageLogic {
	return &SignageLogic{svc: svc}
}

// --- Request DTOs ---

type CreateSignReq struct {
	Name            string `json:"name"`
	Location        string `json:"location"`
	TemplateType    string `json:"template_type"`
	CategoryID      int64  `json:"category_id"`
	RefreshInterval int    `json:"refresh_interval"`
}

type UpdateSignReq struct {
	Name            *string `json:"name"`
	Location        *string `json:"location"`
	TemplateType    *string `json:"template_type"`
	CategoryID      *int64  `json:"category_id"`
	RefreshInterval *int    `json:"refresh_interval"`
	Status          *int8   `json:"status"`
}

type CreateSlideReq struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	ImageURL string `json:"image_url"`
	LinkURL  string `json:"link_url"`
	Duration int    `json:"duration"`
	Sort     int    `json:"sort"`
}

type UpdateSlideReq struct {
	Title    *string `json:"title"`
	Content  *string `json:"content"`
	ImageURL *string `json:"image_url"`
	LinkURL  *string `json:"link_url"`
	Duration *int    `json:"duration"`
	Sort     *int    `json:"sort"`
	Status   *int8   `json:"status"`
}

// --- Sign CRUD ---

func (l *SignageLogic) ListSigns(shopID int64, page, pageSize int) ([]model.Signage, int64, error) {
	var signs []model.Signage
	var total int64

	query := l.svc.DB.Model(&model.Signage{}).Where("shop_id = ?", shopID)
	query.Count(&total)

	err := query.Order("id ASC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&signs).Error

	return signs, total, err
}

func (l *SignageLogic) CreateSign(shopID int64, req *CreateSignReq) (*model.Signage, error) {
	sign := &model.Signage{
		ShopID:          shopID,
		Name:            req.Name,
		Location:        req.Location,
		TemplateType:    req.TemplateType,
		CategoryID:      req.CategoryID,
		RefreshInterval: req.RefreshInterval,
		Status:          1,
	}
	if sign.TemplateType == "" {
		sign.TemplateType = "image_carousel"
	}
	if sign.RefreshInterval == 0 {
		sign.RefreshInterval = 30
	}
	err := l.svc.DB.Create(sign).Error
	return sign, err
}

func (l *SignageLogic) GetSignWithSlides(id int64) (*model.Signage, error) {
	var sign model.Signage
	err := l.svc.DB.Preload("Slides", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort ASC, id ASC")
	}).Where("id = ?", id).First(&sign).Error
	return &sign, err
}

func (l *SignageLogic) UpdateSign(id int64, req *UpdateSignReq) error {
	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Location != nil {
		updates["location"] = *req.Location
	}
	if req.TemplateType != nil {
		updates["template_type"] = *req.TemplateType
	}
	if req.CategoryID != nil {
		updates["category_id"] = *req.CategoryID
	}
	if req.RefreshInterval != nil {
		updates["refresh_interval"] = *req.RefreshInterval
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	return l.svc.DB.Model(&model.Signage{}).Where("id = ?", id).Updates(updates).Error
}

func (l *SignageLogic) DeleteSign(id int64) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("signage_id = ?", id).Delete(&model.SignageSlide{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&model.Signage{}).Error
	})
}

// --- Slide CRUD ---

func (l *SignageLogic) ListSlides(signID int64) ([]model.SignageSlide, error) {
	var slides []model.SignageSlide
	err := l.svc.DB.Where("signage_id = ?", signID).Order("sort ASC, id ASC").Find(&slides).Error
	return slides, err
}

func (l *SignageLogic) CreateSlide(signID int64, req *CreateSlideReq) (*model.SignageSlide, error) {
	slide := &model.SignageSlide{
		SignageID: signID,
		Title:     req.Title,
		Content:   req.Content,
		ImageURL:  req.ImageURL,
		LinkURL:   req.LinkURL,
		Duration:  req.Duration,
		Sort:      req.Sort,
		Status:    1,
	}
	if slide.Duration == 0 {
		slide.Duration = 5
	}
	err := l.svc.DB.Create(slide).Error
	return slide, err
}

func (l *SignageLogic) UpdateSlide(id int64, req *UpdateSlideReq) error {
	updates := map[string]interface{}{}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Content != nil {
		updates["content"] = *req.Content
	}
	if req.ImageURL != nil {
		updates["image_url"] = *req.ImageURL
	}
	if req.LinkURL != nil {
		updates["link_url"] = *req.LinkURL
	}
	if req.Duration != nil {
		updates["duration"] = *req.Duration
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	return l.svc.DB.Model(&model.SignageSlide{}).Where("id = ?", id).Updates(updates).Error
}

func (l *SignageLogic) DeleteSlide(id int64) error {
	return l.svc.DB.Where("id = ?", id).Delete(&model.SignageSlide{}).Error
}
