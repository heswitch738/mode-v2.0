package logic

import (
	"fmt"
	"math/rand"
	"time"

	"mode-v2/service/pay/internal/model"
	"mode-v2/service/pay/internal/svc"

	"gorm.io/gorm"
)

type PayLogic struct {
	svc *svc.ServiceContext
}

func NewPayLogic(svc *svc.ServiceContext) *PayLogic {
	return &PayLogic{svc: svc}
}

// CreatePayment 创建支付单（MVP: 创建后自动模拟支付成功）
func (l *PayLogic) CreatePayment(orderNo string, shopID int64, amount float64, channel string) (*model.Payment, error) {
	transactionNo := fmt.Sprintf("TXN%s%06d", time.Now().Format("20060102150405"), rand.Intn(1000000))

	payment := &model.Payment{
		OrderNo:       orderNo,
		ShopID:        shopID,
		Amount:        amount,
		Channel:       channel,
		Status:        0,
		TransactionNo: transactionNo,
	}
	if err := l.svc.DB.Create(payment).Error; err != nil {
		return nil, err
	}

	// 自动模拟支付成功
	if err := l.NotifyPayment(transactionNo); err != nil {
		// 即使通知失败也返回支付记录，前端可重试
		return payment, nil
	}

	// 重新查询返回最新状态
	l.svc.DB.Where("id = ?", payment.ID).First(payment)
	return payment, nil
}

// NotifyPayment 支付回调通知（模拟）
func (l *PayLogic) NotifyPayment(transactionNo string) error {
	return l.svc.DB.Transaction(func(tx *gorm.DB) error {
		var payment model.Payment
		if err := tx.Where("transaction_no = ?", transactionNo).First(&payment).Error; err != nil {
			return fmt.Errorf("payment not found: %s", transactionNo)
		}
		if payment.Status != 0 {
			return fmt.Errorf("payment already processed, current status: %d", payment.Status)
		}

		now := time.Now()
		// 更新支付记录状态
		if err := tx.Model(&payment).Updates(map[string]interface{}{
			"status":  1,
			"paid_at": now,
		}).Error; err != nil {
			return err
		}

		// 更新订单表支付状态
		result := tx.Exec(
			"UPDATE `order` SET pay_status = 1, pay_channel = ?, pay_time = ? WHERE order_no = ?",
			payment.Channel, now, payment.OrderNo,
		)
		if result.Error != nil {
			return result.Error
		}

		return nil
	})
}

// GetPaymentStatus 查询支付状态
func (l *PayLogic) GetPaymentStatus(orderNo string) (*model.Payment, error) {
	var payment model.Payment
	err := l.svc.DB.Where("order_no = ?", orderNo).Order("created_at DESC").First(&payment).Error
	return &payment, err
}

// GetEnabledChannels 查询门店已启用的支付渠道
func (l *PayLogic) GetEnabledChannels(shopID int64) ([]model.PayChannelConfig, error) {
	var channels []model.PayChannelConfig
	err := l.svc.DB.Where("shop_id = ? AND status = 1", shopID).Order("channel ASC").Find(&channels).Error
	return channels, err
}
