SET NAMES utf8mb4;
USE mode_v2;

CREATE TABLE IF NOT EXISTS `member` (
  `id` BIGINT NOT NULL AUTO_INCREMENT,
  `shop_id` BIGINT NOT NULL DEFAULT 1,
  `name` VARCHAR(50) NOT NULL DEFAULT '' COMMENT '姓名',
  `phone` VARCHAR(20) NOT NULL DEFAULT '' COMMENT '手机号',
  `gender` TINYINT DEFAULT 0 COMMENT '0未知 1男 2女',
  `birthday` VARCHAR(10) DEFAULT '' COMMENT '生日 YYYY-MM-DD',
  `level` INT DEFAULT 1 COMMENT '会员等级 1普通 2银卡 3金卡 4钻石',
  `points` INT DEFAULT 0 COMMENT '积分',
  `balance` DECIMAL(10,2) DEFAULT 0.00 COMMENT '余额',
  `total_spent` DECIMAL(12,2) DEFAULT 0.00 COMMENT '累计消费',
  `visit_count` INT DEFAULT 0 COMMENT '到店次数',
  `status` TINYINT DEFAULT 1 COMMENT '1启用 0禁用',
  `remark` VARCHAR(200) DEFAULT '',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_phone` (`phone`),
  KEY `idx_shop` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
