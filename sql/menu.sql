-- 菜单服务建表脚本
SET NAMES utf8mb4;
USE mode_v2;

-- 分类表
CREATE TABLE IF NOT EXISTS `category` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `name` VARCHAR(50) NOT NULL COMMENT '分类名称',
    `icon` VARCHAR(500) DEFAULT '' COMMENT '分类图标',
    `sort` INT DEFAULT 0 COMMENT '排序',
    `status` TINYINT DEFAULT 1 COMMENT '1启用 0禁用',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜品分类';

-- 菜品表
CREATE TABLE IF NOT EXISTS `dish` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '门店ID',
    `category_id` BIGINT NOT NULL COMMENT '分类ID',
    `name` VARCHAR(100) NOT NULL COMMENT '菜品名称',
    `description` TEXT COMMENT '描述',
    `image` VARCHAR(500) DEFAULT '' COMMENT '图片URL',
    `base_price` DECIMAL(10,2) NOT NULL COMMENT '基础价格',
    `status` TINYINT DEFAULT 1 COMMENT '1上架 0下架',
    `dish_type` TINYINT DEFAULT 1 COMMENT '1单品 2套餐',
    `time_limit` JSON COMMENT '时段限制',
    `sort` INT DEFAULT 0 COMMENT '排序',
    `sales_count` INT DEFAULT 0 COMMENT '销量',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_category` (`shop_id`, `category_id`),
    INDEX `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜品';

-- 套餐关联表
CREATE TABLE IF NOT EXISTS `combo_item` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `combo_id` BIGINT NOT NULL COMMENT '套餐菜品ID',
    `dish_id` BIGINT NOT NULL COMMENT '包含的菜品ID',
    `quantity` INT DEFAULT 1 COMMENT '数量',
    INDEX `idx_combo_id` (`combo_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='套餐关联';

-- 规格表
CREATE TABLE IF NOT EXISTS `dish_spec` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `dish_id` BIGINT NOT NULL COMMENT '菜品ID',
    `name` VARCHAR(50) NOT NULL COMMENT '规格名称（大/中/小份）',
    `price_diff` DECIMAL(10,2) DEFAULT 0 COMMENT '价格差额',
    `is_default` TINYINT DEFAULT 0 COMMENT '是否默认',
    INDEX `idx_dish_id` (`dish_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜品规格';

-- 加料表
CREATE TABLE IF NOT EXISTS `dish_extra` (
    `id` BIGINT PRIMARY KEY AUTO_INCREMENT,
    `dish_id` BIGINT NOT NULL COMMENT '菜品ID',
    `name` VARCHAR(50) NOT NULL COMMENT '加料名称',
    `price_diff` DECIMAL(10,2) DEFAULT 0 COMMENT '价格差额',
    INDEX `idx_dish_id` (`dish_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='菜品加料';

-- 初始数据：默认分类
INSERT INTO `category` (`shop_id`, `name`, `sort`) VALUES
(1, '热菜', 1),
(1, '凉菜', 2),
(1, '主食', 3),
(1, '汤品', 4),
(1, '饮品', 5),
(1, '套餐', 6);

-- 初始菜品数据
INSERT INTO `dish` (`id`, `shop_id`, `category_id`, `name`, `description`, `base_price`, `dish_type`, `sort`) VALUES
-- 热菜 (category_id=1)
(1,  1, 1, '红烧肉',     '五花肉慢炖，肥而不腻，入口即化',           38.00, 1, 1),
(2,  1, 1, '宫保鸡丁',   '鸡丁配花生米，香辣可口',                   32.00, 1, 2),
(3,  1, 1, '番茄炒蛋',   '新鲜番茄配土鸡蛋，酸甜下饭',               22.00, 1, 3),
(4,  1, 1, '青椒肉丝',   '青椒炒猪肉丝，家常味道',                   28.00, 1, 4),
(5,  1, 1, '土豆烧牛肉', '牛肉炖土豆，软烂入味',                     42.00, 1, 5),
(6,  1, 1, '麻婆豆腐',   '嫩豆腐配肉末，麻辣鲜香',                   24.00, 1, 6),
(7,  1, 1, '回锅肉',     '五花肉配蒜苗，川味经典',                   35.00, 1, 7),
(8,  1, 1, '清炒时蔬',   '当季新鲜蔬菜清炒',                         18.00, 1, 8),
-- 凉菜 (category_id=2)
(9,  1, 2, '拍黄瓜',     '蒜泥拍黄瓜，清爽开胃',                     12.00, 1, 1),
(10, 1, 2, '凉拌木耳',   '黑木耳凉拌，口感脆嫩',                     15.00, 1, 2),
(11, 1, 2, '凉拌腐竹',   '腐竹配黄瓜丝，香辣爽口',                   14.00, 1, 3),
(12, 1, 2, '糖醋萝卜',   '酸甜脆爽的腌萝卜',                         10.00, 1, 4),
-- 主食 (category_id=3)
(13, 1, 3, '蛋炒饭',     '鸡蛋炒饭，粒粒分明',                       15.00, 1, 1),
(14, 1, 3, '扬州炒饭',   '火腿虾仁蛋炒饭',                           22.00, 1, 2),
(15, 1, 3, '手擀面',     '手工面条配浇头',                           18.00, 1, 3),
(16, 1, 3, '米饭',       '东北大米饭',                                3.00, 1, 4),
-- 汤品 (category_id=4)
(17, 1, 4, '番茄蛋汤',   '番茄鸡蛋汤，酸甜暖胃',                     12.00, 1, 1),
(18, 1, 4, '紫菜蛋花汤', '紫菜蛋花汤，清淡鲜美',                     10.00, 1, 2),
(19, 1, 4, '酸辣汤',     '酸辣开胃汤',                               14.00, 1, 3),
-- 饮品 (category_id=5)
(20, 1, 5, '可乐',       '冰镇可口可乐 330ml',                        5.00, 1, 1),
(21, 1, 5, '啤酒',       '本地鲜啤 500ml',                            8.00, 1, 2),
(22, 1, 5, '鲜榨橙汁',   '现榨橙汁一杯',                             12.00, 1, 3),
-- 套餐 (category_id=6)
(23, 1, 6, '单人套餐A',  '红烧肉+米饭+时蔬+可乐',                    48.00, 2, 1),
(24, 1, 6, '单人套餐B',  '宫保鸡丁+米饭+蛋汤+可乐',                  45.00, 2, 2),
(25, 1, 6, '双人套餐',   '红烧肉+番茄炒蛋+米饭x2+汤+饮品x2',         88.00, 2, 3);

-- 菜品规格（大/中/小份）
INSERT INTO `dish_spec` (`dish_id`, `name`, `price_diff`, `is_default`) VALUES
(1,  '小份', -10.00, 0),
(1,  '中份', 0.00,   1),
(1,  '大份', 15.00,  0),
(2,  '小份', -8.00,  0),
(2,  '中份', 0.00,   1),
(2,  '大份', 12.00,  0),
(5,  '小份', -12.00, 0),
(5,  '中份', 0.00,   1),
(5,  '大份', 18.00,  0),
(7,  '小份', -10.00, 0),
(7,  '中份', 0.00,   1),
(7,  '大份', 15.00,  0);

-- 菜品加料
INSERT INTO `dish_extra` (`dish_id`, `name`, `price_diff`) VALUES
(8,  '加肉片', 8.00),
(8,  '加蒜蓉', 2.00),
(13, '加蛋',   3.00),
(13, '加火腿', 5.00),
(15, '加面',   3.00),
(15, '加蛋',   3.00),
(17, '加蛋',   3.00),
(17, '加豆腐', 2.00);

-- 套餐组成
INSERT INTO `combo_item` (`combo_id`, `dish_id`, `quantity`) VALUES
-- 单人套餐A: 红烧肉+米饭+时蔬+可乐
(23, 1,  1),
(23, 16, 1),
(23, 8,  1),
(23, 20, 1),
-- 单人套餐B: 宫保鸡丁+米饭+蛋汤+可乐
(24, 2,  1),
(24, 16, 1),
(24, 17, 1),
(24, 20, 1),
-- 双人套餐: 红烧肉+番茄炒蛋+米饭x2+汤+饮品x2
(25, 1,  1),
(25, 3,  1),
(25, 16, 2),
(25, 17, 1),
(25, 20, 2);
