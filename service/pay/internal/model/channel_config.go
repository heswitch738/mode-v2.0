package model

import "time"

// PayChannelConfig 支付渠道配置
type PayChannelConfig struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	ShopID    int64     `gorm:"not null;default:1;uniqueIndex:uk_shop_channel" json:"shop_id"`
	Channel   string    `gorm:"size:30;not null;uniqueIndex:uk_shop_channel" json:"channel"`
	AppID     string    `gorm:"size:100;default:''" json:"app_id"`
	AppSecret string    `gorm:"size:200;default:''" json:"-"`
	MchID     string    `gorm:"size:50;default:''" json:"mch_id"`
	CertPath  string    `gorm:"size:200;default:''" json:"cert_path"`
	Extra     string    `gorm:"type:json" json:"extra"`
	Status    int8      `gorm:"default:1" json:"status"` // 1启用 0禁用
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (PayChannelConfig) TableName() string { return "pay_channel_config" }
