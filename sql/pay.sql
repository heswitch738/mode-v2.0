SET NAMES utf8mb4;
USE mode_v2;

CREATE TABLE IF NOT EXISTS `payment` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `order_no` VARCHAR(32) NOT NULL COMMENT '订单号',
    `shop_id` BIGINT NOT NULL DEFAULT 1,
    `amount` DECIMAL(10,2) NOT NULL COMMENT '支付金额',
    `channel` VARCHAR(20) NOT NULL COMMENT '支付渠道: cash/wechat/alipay',
    `status` TINYINT DEFAULT 0 COMMENT '0待支付 1已支付 2已退款',
    `transaction_no` VARCHAR(64) DEFAULT '' COMMENT '交易流水号',
    `paid_at` DATETIME COMMENT '支付时间',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_order_no` (`order_no`),
    INDEX `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='支付记录';
