package logic

import (
	"mode-v2/service/notify/internal/model"
	"mode-v2/service/notify/internal/svc"
)

type NotifyLogic struct {
	svc *svc.ServiceContext
}

func NewNotifyLogic(svc *svc.ServiceContext) *NotifyLogic {
	return &NotifyLogic{svc: svc}
}

// SendNotification 发送通知
func (l *NotifyLogic) SendNotification(shopID, userID int64, title, content, ntype string) error {
	notification := &model.Notification{
		ShopID:  shopID,
		UserID:  userID,
		Title:   title,
		Content: content,
		Type:    ntype,
		IsRead:  0,
	}
	return l.svc.DB.Create(notification).Error
}

// ListNotifications 获取通知列表
func (l *NotifyLogic) ListNotifications(shopID, userID int64, page, pageSize int) ([]model.Notification, int64, error) {
	var notifications []model.Notification
	var total int64

	query := l.svc.DB.Model(&model.Notification{}).
		Where("shop_id = ? AND (user_id = ? OR user_id = 0)", shopID, userID)

	query.Count(&total)
	err := query.
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&notifications).Error

	return notifications, total, err
}

// MarkRead 标记单条已读
func (l *NotifyLogic) MarkRead(id int64) error {
	return l.svc.DB.Model(&model.Notification{}).Where("id = ?", id).Update("is_read", 1).Error
}

// MarkAllRead 标记全部已读
func (l *NotifyLogic) MarkAllRead(shopID, userID int64) error {
	return l.svc.DB.Model(&model.Notification{}).
		Where("shop_id = ? AND (user_id = ? OR user_id = 0) AND is_read = 0", shopID, userID).
		Update("is_read", 1).Error
}

// GetUnreadCount 获取未读数量
func (l *NotifyLogic) GetUnreadCount(shopID, userID int64) (int64, error) {
	var count int64
	err := l.svc.DB.Model(&model.Notification{}).
		Where("shop_id = ? AND (user_id = ? OR user_id = 0) AND is_read = 0", shopID, userID).
		Count(&count).Error
	return count, err
}
