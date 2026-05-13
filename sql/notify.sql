-- 通知服务建表脚本
SET NAMES utf8mb4;
USE mode_v2;

-- 通知表
CREATE TABLE IF NOT EXISTS `notification` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `user_id` BIGINT NOT NULL DEFAULT 0 COMMENT '0=全体',
    `title` VARCHAR(100) NOT NULL COMMENT '标题',
    `content` TEXT COMMENT '内容',
    `type` VARCHAR(30) DEFAULT 'system' COMMENT 'system/order/stock',
    `is_read` TINYINT DEFAULT 0 COMMENT '0未读 1已读',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_shop_user` (`shop_id`, `user_id`),
    INDEX `idx_is_read` (`is_read`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='通知';
