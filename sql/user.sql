SET NAMES utf8mb4;
USE mode_v2;

-- 用户表
CREATE TABLE IF NOT EXISTS `user` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
  `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '店铺ID',
  `username` VARCHAR(50) NOT NULL COMMENT '用户名',
  `password` VARCHAR(200) NOT NULL COMMENT '密码(bcrypt哈希)',
  `real_name` VARCHAR(50) DEFAULT '' COMMENT '真实姓名',
  `phone` VARCHAR(20) DEFAULT '' COMMENT '手机号',
  `role` VARCHAR(20) NOT NULL DEFAULT 'waiter' COMMENT '角色: admin超级管理员, manager店长, cashier收银员, kitchen厨师, waiter服务员',
  `status` TINYINT DEFAULT 1 COMMENT '状态 0禁用 1启用',
  `last_login_at` DATETIME DEFAULT NULL COMMENT '最后登录时间',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`),
  KEY `idx_shop_id` (`shop_id`),
  KEY `idx_role` (`role`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 预置账号（密码均为 xxx123 格式，bcrypt哈希）
INSERT INTO `user` (`shop_id`, `username`, `password`, `real_name`, `phone`, `role`) VALUES
(1, 'admin',    '$2a$10$lDiQGnZf5wgYUemwwR2OWu5/7cnviKzazt1.PHme6bDIJ/NwFBDS6', '系统管理员', '13800000001', 'admin'),
(1, 'manager',  '$2a$10$OwWxyQpxYPxix4N9DZf3KePklZuKbhDKW6W3.rAS/ULMWGHheHTha', '张店长',     '13800000002', 'manager'),
(1, 'cashier',  '$2a$10$uWWeeF9Ta06nvhKxfgCcq.lcTAOTx.kcoCKe5wt26seDwUfiYDdky', '李收银',     '13800000003', 'cashier'),
(1, 'kitchen',  '$2a$10$jaK6/l77mC70JB9C1cxe.ewyduoFFbAD5jxZ71pBHTc.x7Sr2M6BW', '王厨师',     '13800000004', 'kitchen'),
(1, 'waiter',   '$2a$10$oSDqG6XiDKpQvrxWv8eawe4JWhpLlEkovAewSxdf.a842wdG2u6.e', '赵服务',     '13800000005', 'waiter');

-- 角色权限表
CREATE TABLE IF NOT EXISTS `role_permissions` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '主键',
  `shop_id` BIGINT NOT NULL DEFAULT 1 COMMENT '店铺ID',
  `role` VARCHAR(20) NOT NULL COMMENT '角色',
  `menu_path` VARCHAR(100) NOT NULL COMMENT '菜单路径',
  `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  KEY `idx_shop_role` (`shop_id`, `role`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='角色权限表';
