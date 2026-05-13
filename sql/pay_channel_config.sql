-- 支付渠道配置表
SET NAMES utf8mb4;
USE mode_v2;

CREATE TABLE IF NOT EXISTS `pay_channel_config` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `channel` VARCHAR(30) NOT NULL COMMENT '渠道标识: cash/wechat/alipay/unionpay/meituan_pay/douyin_pay/jd_pay/apple_pay',
    `app_id` VARCHAR(100) DEFAULT '' COMMENT '应用ID',
    `app_secret` VARCHAR(200) DEFAULT '' COMMENT '应用密钥',
    `mch_id` VARCHAR(50) DEFAULT '' COMMENT '商户号',
    `cert_path` VARCHAR(200) DEFAULT '' COMMENT '证书路径',
    `extra` JSON COMMENT '扩展配置',
    `status` TINYINT DEFAULT 1 COMMENT '1启用 0禁用',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_shop_channel` (`shop_id`, `channel`),
    KEY `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='支付渠道配置';
