SET NAMES utf8mb4;
USE mode_v2;

-- 招牌配置表
CREATE TABLE IF NOT EXISTS `signage` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
  `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '店铺ID',
  `name` VARCHAR(50) NOT NULL COMMENT '招牌名称',
  `location` VARCHAR(100) DEFAULT '' COMMENT '安装位置',
  `template_type` VARCHAR(30) NOT NULL DEFAULT 'image_carousel' COMMENT '模板类型: image_carousel 图片轮播, text_image 图文混排, menu 菜单展示',
  `category_id` BIGINT DEFAULT 0 COMMENT '菜单模板关联的分类ID（0=全部）',
  `refresh_interval` INT DEFAULT 30 COMMENT '刷新间隔（秒）',
  `status` TINYINT DEFAULT 1 COMMENT '状态 0停用 1启用',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='招牌配置表';

-- 招牌内容项表（轮播图/图文内容）
CREATE TABLE IF NOT EXISTS `signage_slide` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
  `signage_id` BIGINT NOT NULL COMMENT '招牌ID',
  `title` VARCHAR(100) DEFAULT '' COMMENT '标题',
  `content` TEXT COMMENT '正文内容',
  `image_url` VARCHAR(500) DEFAULT '' COMMENT '图片URL',
  `link_url` VARCHAR(500) DEFAULT '' COMMENT '链接URL',
  `duration` INT DEFAULT 5 COMMENT '展示时长（秒）',
  `sort` INT DEFAULT 0 COMMENT '排序',
  `status` TINYINT DEFAULT 1 COMMENT '状态 0停用 1启用',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_signage_id` (`signage_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='招牌内容项表';

-- 预置6块招牌
INSERT INTO `signage` (`shop_id`, `name`, `location`, `template_type`, `refresh_interval`) VALUES
(1, '入口招牌', '大门入口处', 'image_carousel', 10),
(1, '收银台上方', '收银台正上方', 'text_image', 30),
(1, '左侧墙', '大厅左侧墙面', 'menu', 60),
(1, '右侧墙', '大厅右侧墙面', 'image_carousel', 10),
(1, '吧台区', '吧台区域', 'text_image', 30),
(1, '包间走廊', '包间走廊通道', 'menu', 60);

-- 示例内容：入口招牌的轮播图
INSERT INTO `signage_slide` (`signage_id`, `title`, `content`, `image_url`, `duration`, `sort`) VALUES
(1, '新店开业', '全场8折优惠', '', 8, 1),
(1, '招牌推荐', '秘制红烧肉 限时特价', '', 8, 2),
(1, '会员专享', '充300送50', '', 8, 3);

-- 示例内容：收银台图文
INSERT INTO `signage_slide` (`signage_id`, `title`, `content`, `image_url`, `duration`, `sort`) VALUES
(2, '今日特价', '红烧排骨 ¥38 原价¥58', '', 10, 1),
(2, '好评有礼', '扫码好评送小菜一份', '', 10, 2);

-- 示例内容：吧台区图文
INSERT INTO `signage_slide` (`signage_id`, `title`, `content`, `image_url`, `duration`, `sort`) VALUES
(5, '精选饮品', '鲜榨果汁 买一送一', '', 10, 1),
(5, '啤酒特惠', '进口精酿 第二杯半价', '', 10, 2);
