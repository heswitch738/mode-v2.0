-- 订单服务建表脚本
SET NAMES utf8mb4;
USE mode_v2;

-- 订单主表
CREATE TABLE IF NOT EXISTS `order` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `order_no` VARCHAR(32) UNIQUE NOT NULL COMMENT '订单号',
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `order_type` TINYINT NOT NULL COMMENT '1堂食 2外卖 3自提',
    `platform` TINYINT DEFAULT 0 COMMENT '0自有 1美团 2饿了么 3抖音外卖 4京东外卖 5快手外卖 6支付宝口碑',
    `platform_order_no` VARCHAR(64) DEFAULT '' COMMENT '平台订单号',
    `table_no` VARCHAR(20) DEFAULT '' COMMENT '桌号',
    `queue_no` VARCHAR(20) DEFAULT '' COMMENT '排队号',
    `people_count` INT DEFAULT 1 COMMENT '用餐人数',
    `status` TINYINT DEFAULT 0 COMMENT '0待确认 1已确认 2制作中 3已出餐 4已完成 5已取消',
    `total_amount` DECIMAL(10,2) NOT NULL COMMENT '订单总额',
    `discount_amount` DECIMAL(10,2) DEFAULT 0 COMMENT '优惠金额',
    `pay_amount` DECIMAL(10,2) NOT NULL COMMENT '实付金额',
    `pay_status` TINYINT DEFAULT 0 COMMENT '0未支付 1已支付 2已退款',
    `pay_channel` VARCHAR(20) DEFAULT '' COMMENT '支付渠道: cash/wechat/alipay/unionpay/meituan_pay/douyin_pay/jd_pay/apple_pay',
    `pay_time` DATETIME COMMENT '支付时间',
    `remark` TEXT COMMENT '备注',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`),
    INDEX `idx_order_no` (`order_no`),
    INDEX `idx_status` (`status`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单';

-- 订单项表
CREATE TABLE IF NOT EXISTS `order_item` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `order_id` BIGINT NOT NULL COMMENT '订单ID',
    `dish_id` BIGINT NOT NULL COMMENT '菜品ID',
    `dish_name` VARCHAR(100) NOT NULL COMMENT '菜品名称',
    `dish_image` VARCHAR(500) DEFAULT '' COMMENT '菜品图片',
    `spec_name` VARCHAR(50) DEFAULT '' COMMENT '规格',
    `extras` JSON COMMENT '加料',
    `quantity` INT NOT NULL COMMENT '数量',
    `unit_price` DECIMAL(10,2) NOT NULL COMMENT '单价',
    `subtotal` DECIMAL(10,2) NOT NULL COMMENT '小计',
    `remark` VARCHAR(200) DEFAULT '' COMMENT '单品备注',
    INDEX `idx_order_id` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单项';

-- 桌台表
CREATE TABLE IF NOT EXISTS `table_info` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `table_no` VARCHAR(20) NOT NULL COMMENT '桌号',
    `capacity` INT DEFAULT 4 COMMENT '容纳人数',
    `status` TINYINT DEFAULT 0 COMMENT '0空闲 1用餐中 2已预订',
    `current_order_id` BIGINT DEFAULT NULL COMMENT '当前订单ID',
    `area` VARCHAR(50) DEFAULT '大厅' COMMENT '区域',
    `qr_code` VARCHAR(500) DEFAULT '' COMMENT '点餐二维码',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_shop_table` (`shop_id`, `table_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='桌台';

-- 排队表
CREATE TABLE IF NOT EXISTS `queue_record` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `queue_no` VARCHAR(20) NOT NULL COMMENT '排队号',
    `phone` VARCHAR(20) DEFAULT '' COMMENT '手机号',
    `people_count` INT DEFAULT 1 COMMENT '用餐人数',
    `status` TINYINT DEFAULT 0 COMMENT '0等待 1已叫号 2已就座 3已取消',
    `called_at` DATETIME COMMENT '叫号时间',
    `seated_at` DATETIME COMMENT '入座时间',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_shop_status` (`shop_id`, `status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='排队记录';

-- 初始桌台数据
INSERT INTO `table_info` (`shop_id`, `table_no`, `capacity`, `area`) VALUES
(1, 'A1', 4, '大厅'),
(1, 'A2', 4, '大厅'),
(1, 'A3', 4, '大厅'),
(1, 'A4', 6, '大厅'),
(1, 'B1', 8, '包间'),
(1, 'B2', 8, '包间'),
(1, 'B3', 10, '包间'),
(1, 'C1', 2, '吧台'),
(1, 'C2', 2, '吧台');
