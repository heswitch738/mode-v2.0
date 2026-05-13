-- 库存服务建表脚本
SET NAMES utf8mb4;
USE mode_v2;

-- 原料表
CREATE TABLE IF NOT EXISTS `ingredient` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `name` VARCHAR(100) NOT NULL COMMENT '原料名称',
    `unit` VARCHAR(20) NOT NULL COMMENT '单位（kg/个/瓶/袋）',
    `category` VARCHAR(50) DEFAULT '' COMMENT '分类（蔬菜/肉类/调料/酒水）',
    `status` TINYINT DEFAULT 1 COMMENT '1启用 0禁用',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='原料';

-- 库存表
CREATE TABLE IF NOT EXISTS `stock` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `ingredient_id` BIGINT NOT NULL COMMENT '原料ID',
    `quantity` DECIMAL(10,2) NOT NULL DEFAULT 0 COMMENT '当前库存',
    `warning_line` DECIMAL(10,2) DEFAULT 0 COMMENT '预警线',
    `cost_price` DECIMAL(10,2) DEFAULT 0 COMMENT '进价',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY `uk_shop_ingredient` (`shop_id`, `ingredient_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='库存';

-- 菜品原料关联表（BOM）
CREATE TABLE IF NOT EXISTS `dish_ingredient` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `dish_id` BIGINT NOT NULL COMMENT '菜品ID',
    `ingredient_id` BIGINT NOT NULL COMMENT '原料ID',
    `quantity` DECIMAL(10,4) NOT NULL COMMENT '单份用量',
    INDEX `idx_dish_id` (`dish_id`),
    INDEX `idx_ingredient_id` (`ingredient_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜品原料关联';

-- 库存流水表
CREATE TABLE IF NOT EXISTS `stock_log` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `ingredient_id` BIGINT NOT NULL COMMENT '原料ID',
    `change_qty` DECIMAL(10,2) NOT NULL COMMENT '变动数量（正入库 负出库）',
    `before_qty` DECIMAL(10,2) NOT NULL COMMENT '变动前数量',
    `after_qty` DECIMAL(10,2) NOT NULL COMMENT '变动后数量',
    `cost_price` DECIMAL(10,2) DEFAULT 0 COMMENT '当期单价',
    `type` TINYINT NOT NULL COMMENT '1入库 2订单扣减 3盘点调整 4损耗',
    `reason` VARCHAR(200) DEFAULT '' COMMENT '原因',
    `ref_id` BIGINT DEFAULT NULL COMMENT '关联单号',
    `operator` VARCHAR(50) DEFAULT '' COMMENT '操作人',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_shop_ingredient` (`shop_id`, `ingredient_id`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='库存流水';

-- 采购单表
CREATE TABLE IF NOT EXISTS `purchase_order` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `order_no` VARCHAR(32) UNIQUE NOT NULL COMMENT '采购单号',
    `supplier` VARCHAR(100) DEFAULT '' COMMENT '供应商',
    `status` TINYINT DEFAULT 0 COMMENT '0待审核 1已审核 2已入库 3已取消',
    `total_amount` DECIMAL(10,2) DEFAULT 0 COMMENT '总金额',
    `remark` TEXT COMMENT '备注',
    `operator` VARCHAR(50) DEFAULT '' COMMENT '操作人',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购单';

-- 采购单明细
CREATE TABLE IF NOT EXISTS `purchase_order_item` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `purchase_order_id` BIGINT NOT NULL COMMENT '采购单ID',
    `ingredient_id` BIGINT NOT NULL COMMENT '原料ID',
    `quantity` DECIMAL(10,2) NOT NULL COMMENT '采购数量',
    `unit_price` DECIMAL(10,2) NOT NULL COMMENT '单价',
    `subtotal` DECIMAL(10,2) NOT NULL COMMENT '小计',
    INDEX `idx_purchase_order_id` (`purchase_order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='采购单明细';

-- 初始原料数据
INSERT INTO `ingredient` (`shop_id`, `name`, `unit`, `category`) VALUES
(1, '大米', 'kg', '主食'),
(1, '猪肉', 'kg', '肉类'),
(1, '牛肉', 'kg', '肉类'),
(1, '鸡肉', 'kg', '肉类'),
(1, '青菜', 'kg', '蔬菜'),
(1, '番茄', 'kg', '蔬菜'),
(1, '土豆', 'kg', '蔬菜'),
(1, '食用油', '瓶', '调料'),
(1, '酱油', '瓶', '调料'),
(1, '盐', '袋', '调料'),
(1, '可乐', '瓶', '饮品'),
(1, '啤酒', '瓶', '饮品');

-- 初始库存
INSERT INTO `stock` (`shop_id`, `ingredient_id`, `quantity`, `warning_line`, `cost_price`) VALUES
(1, 1, 100, 20, 3.50),
(1, 2, 50, 10, 25.00),
(1, 3, 30, 8, 45.00),
(1, 4, 40, 10, 18.00),
(1, 5, 60, 15, 5.00),
(1, 6, 40, 10, 6.00),
(1, 7, 50, 12, 4.00),
(1, 8, 20, 5, 35.00),
(1, 9, 15, 3, 12.00),
(1, 10, 30, 10, 2.00),
(1, 11, 100, 20, 3.00),
(1, 12, 80, 15, 5.00);

-- 菜品原料配方（BOM）
INSERT INTO `dish_ingredient` (`dish_id`, `ingredient_id`, `quantity`) VALUES
-- 红烧肉: 猪肉0.3kg, 食用油0.02瓶, 酱油0.03瓶, 盐0.01袋
(1, 2,  0.3000),
(1, 8,  0.0200),
(1, 9,  0.0300),
(1, 10, 0.0100),
-- 宫保鸡丁: 鸡肉0.25kg, 食用油0.02瓶, 酱油0.02瓶, 盐0.01袋
(2, 4,  0.2500),
(2, 8,  0.0200),
(2, 9,  0.0200),
(2, 10, 0.0100),
-- 番茄炒蛋: 番茄0.2kg, 食用油0.02瓶, 盐0.01袋
(3, 6,  0.2000),
(3, 8,  0.0200),
(3, 10, 0.0100),
-- 青椒肉丝: 猪肉0.2kg, 青菜0.1kg, 食用油0.02瓶, 盐0.01袋
(4, 2,  0.2000),
(4, 5,  0.1000),
(4, 8,  0.0200),
(4, 10, 0.0100),
-- 土豆烧牛肉: 牛肉0.3kg, 土豆0.2kg, 食用油0.02瓶, 酱油0.03瓶, 盐0.01袋
(5, 3,  0.3000),
(5, 7,  0.2000),
(5, 8,  0.0200),
(5, 9,  0.0300),
(5, 10, 0.0100),
-- 麻婆豆腐: 猪肉0.1kg, 食用油0.02瓶, 酱油0.02瓶, 盐0.01袋
(6, 2,  0.1000),
(6, 8,  0.0200),
(6, 9,  0.0200),
(6, 10, 0.0100),
-- 回锅肉: 猪肉0.3kg, 青菜0.1kg, 食用油0.02瓶, 酱油0.02瓶, 盐0.01袋
(7, 2,  0.3000),
(7, 5,  0.1000),
(7, 8,  0.0200),
(7, 9,  0.0200),
(7, 10, 0.0100),
-- 清炒时蔬: 青菜0.3kg, 食用油0.02瓶, 盐0.01袋
(8, 5,  0.3000),
(8, 8,  0.0200),
(8, 10, 0.0100),
-- 拍黄瓜: 青菜0.2kg, 盐0.01袋
(9, 5,  0.2000),
(9, 10, 0.0100),
-- 凉拌木耳: 食用油0.01瓶, 酱油0.02瓶, 盐0.01袋
(10, 8,  0.0100),
(10, 9,  0.0200),
(10, 10, 0.0100),
-- 凉拌腐竹: 食用油0.01瓶, 酱油0.02瓶, 盐0.01袋
(11, 8,  0.0100),
(11, 9,  0.0200),
(11, 10, 0.0100),
-- 糖醋萝卜: 盐0.01袋
(12, 10, 0.0100),
-- 蛋炒饭: 大米0.15kg, 食用油0.02瓶, 盐0.01袋
(13, 1,  0.1500),
(13, 8,  0.0200),
(13, 10, 0.0100),
-- 扬州炒饭: 大米0.15kg, 猪肉0.1kg, 食用油0.02瓶, 盐0.01袋
(14, 1,  0.1500),
(14, 2,  0.1000),
(14, 8,  0.0200),
(14, 10, 0.0100),
-- 手擀面: 大米0.2kg, 食用油0.01瓶, 盐0.01袋
(15, 1,  0.2000),
(15, 8,  0.0100),
(15, 10, 0.0100),
-- 米饭: 大米0.15kg
(16, 1,  0.1500),
-- 番茄蛋汤: 番茄0.15kg, 食用油0.01瓶, 盐0.01袋
(17, 6,  0.1500),
(17, 8,  0.0100),
(17, 10, 0.0100),
-- 紫菜蛋花汤: 盐0.01袋
(18, 10, 0.0100),
-- 酸辣汤: 食用油0.01瓶, 盐0.01袋
(19, 8,  0.0100),
(19, 10, 0.0100),
-- 可乐
(20, 11, 1.0000),
-- 啤酒
(21, 12, 1.0000);
