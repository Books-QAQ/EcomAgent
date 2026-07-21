-- ============================================
-- E-Commerce AI Agent — 数据库迁移脚本
-- ============================================

CREATE DATABASE IF NOT EXISTS ecommerce
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE ecommerce;

-- ==================== 用户与店铺 ====================

CREATE TABLE IF NOT EXISTS `user` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `username` VARCHAR(64) NOT NULL UNIQUE,
    `password_hash` VARCHAR(255) NOT NULL,
    `phone` VARCHAR(20) DEFAULT '',
    `email` VARCHAR(128) DEFAULT '',
    `avatar` VARCHAR(512) DEFAULT '',
    `role` TINYINT NOT NULL DEFAULT 1 COMMENT '1:商家 2:管理员',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:正常 2:禁用',
    `last_login_at` DATETIME,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_phone` (`phone`),
    INDEX `idx_email` (`email`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

CREATE TABLE IF NOT EXISTS `shop` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `name` VARCHAR(128) NOT NULL,
    `logo` VARCHAR(512) DEFAULT '',
    `contact_name` VARCHAR(64) DEFAULT '',
    `contact_phone` VARCHAR(20) DEFAULT '',
    `address` JSON COMMENT '发货/退货地址',
    `status` TINYINT DEFAULT 1 COMMENT '1:正常 2:停用',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_user_id` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='店铺表';

-- ==================== 订单 ====================

CREATE TABLE IF NOT EXISTS `order` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `order_no` VARCHAR(32) NOT NULL UNIQUE COMMENT '订单编号',
    `shop_id` BIGINT UNSIGNED NOT NULL,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `buyer_name` VARCHAR(64) NOT NULL COMMENT '收货人',
    `buyer_phone` VARCHAR(20) NOT NULL,
    `buyer_address` JSON NOT NULL COMMENT '收货地址',
    `total_amount` DECIMAL(10,2) NOT NULL,
    `status` TINYINT NOT NULL DEFAULT 1,
    `source` TINYINT NOT NULL DEFAULT 1 COMMENT '1:手动 2:AI助手 3:批量导入',
    `ai_session_id` VARCHAR(64) DEFAULT '',
    `note` VARCHAR(512) DEFAULT '',
    `paid_at` DATETIME,
    `shipped_at` DATETIME,
    `delivered_at` DATETIME,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_created_at` (`created_at`),
    INDEX `idx_ai_session` (`ai_session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单表';

CREATE TABLE IF NOT EXISTS `order_item` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `order_id` BIGINT UNSIGNED NOT NULL,
    `product_name` VARCHAR(256) NOT NULL,
    `sku_code` VARCHAR(64) DEFAULT '',
    `spec` JSON COMMENT '规格',
    `quantity` INT NOT NULL DEFAULT 1,
    `unit_price` DECIMAL(10,2) NOT NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_order_id` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单商品表';

CREATE TABLE IF NOT EXISTS `order_log` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `order_id` BIGINT UNSIGNED NOT NULL,
    `from_status` TINYINT,
    `to_status` TINYINT NOT NULL,
    `operator` VARCHAR(64) NOT NULL,
    `remark` VARCHAR(512) DEFAULT '',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_order_id` (`order_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单操作日志';

-- ==================== 发货与物流 ====================

CREATE TABLE IF NOT EXISTS `shipment` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `shipment_no` VARCHAR(32) NOT NULL UNIQUE,
    `shop_id` BIGINT UNSIGNED NOT NULL,
    `order_id` BIGINT UNSIGNED NOT NULL UNIQUE,
    `provider_code` VARCHAR(32) NOT NULL,
    `provider_name` VARCHAR(64) NOT NULL,
    `shipping_fee` DECIMAL(10,2) NOT NULL DEFAULT 0,
    `sender_address` JSON NOT NULL,
    `receiver_address` JSON NOT NULL,
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:待揽收 2:已揽收 3:运输中 4:派送中 5:已签收 6:异常',
    `operator` VARCHAR(64) NOT NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_provider` (`provider_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='发货单表';

CREATE TABLE IF NOT EXISTS `waybill` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `shipment_id` BIGINT UNSIGNED NOT NULL,
    `waybill_no` VARCHAR(64) NOT NULL,
    `provider_code` VARCHAR(32) NOT NULL,
    `e_waybill_data` JSON,
    `print_status` TINYINT DEFAULT 0,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE INDEX `idx_waybill_no` (`waybill_no`),
    INDEX `idx_shipment_id` (`shipment_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='运单表';

CREATE TABLE IF NOT EXISTS `track_event` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `waybill_no` VARCHAR(64) NOT NULL,
    `status` VARCHAR(32) NOT NULL,
    `status_desc` VARCHAR(256) NOT NULL,
    `location` VARCHAR(256) DEFAULT '',
    `event_time` DATETIME NOT NULL,
    `raw_data` JSON,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_waybill_no` (`waybill_no`),
    INDEX `idx_event_time` (`event_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物流轨迹事件表';

-- ==================== 异常管理 ====================

CREATE TABLE IF NOT EXISTS `shipment_exception` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `shipment_id` BIGINT UNSIGNED NOT NULL,
    `waybill_no` VARCHAR(64) NOT NULL,
    `exception_type` VARCHAR(32) NOT NULL COMMENT 'DELAY/LOST/DAMAGED/REJECTED/ADDRESS_ERROR',
    `exception_desc` VARCHAR(512) NOT NULL,
    `severity` TINYINT NOT NULL DEFAULT 1 COMMENT '1:低 2:中 3:高 4:紧急',
    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '1:待处理 2:处理中 3:已解决 4:已关闭',
    `resolution` VARCHAR(512) DEFAULT '',
    `resolved_at` DATETIME,
    `detected_by` VARCHAR(32) NOT NULL COMMENT 'SYSTEM/AI/MANUAL',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_shipment_id` (`shipment_id`),
    INDEX `idx_status` (`status`),
    INDEX `idx_exception_type` (`exception_type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物流异常表';

-- ==================== 退货 ====================

CREATE TABLE IF NOT EXISTS `return_order` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `return_no` VARCHAR(32) NOT NULL UNIQUE,
    `order_id` BIGINT UNSIGNED NOT NULL,
    `shop_id` BIGINT UNSIGNED NOT NULL,
    `reason` VARCHAR(512) NOT NULL,
    `return_type` TINYINT NOT NULL COMMENT '1:退货退款 2:仅退款 3:换货',
    `status` TINYINT NOT NULL DEFAULT 1,
    `refund_amount` DECIMAL(10,2) DEFAULT 0,
    `inspection_result` VARCHAR(512) DEFAULT '',
    `operator` VARCHAR(64) DEFAULT '',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_order_id` (`order_id`),
    INDEX `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='退货单表';

-- ==================== 库存 ====================

CREATE TABLE IF NOT EXISTS `warehouse` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `shop_id` BIGINT UNSIGNED NOT NULL,
    `name` VARCHAR(128) NOT NULL,
    `address` JSON,
    `status` TINYINT DEFAULT 1,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_shop_id` (`shop_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='仓库表';

CREATE TABLE IF NOT EXISTS `inventory` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `warehouse_id` BIGINT UNSIGNED NOT NULL,
    `sku_code` VARCHAR(64) NOT NULL,
    `product_name` VARCHAR(256) NOT NULL,
    `total_stock` INT NOT NULL DEFAULT 0,
    `available_stock` INT NOT NULL DEFAULT 0,
    `reserved_stock` INT NOT NULL DEFAULT 0,
    `low_stock_threshold` INT NOT NULL DEFAULT 10,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE INDEX `idx_warehouse_sku` (`warehouse_id`, `sku_code`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='库存表';

CREATE TABLE IF NOT EXISTS `inventory_log` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `warehouse_id` BIGINT UNSIGNED NOT NULL,
    `sku_code` VARCHAR(64) NOT NULL,
    `change_type` VARCHAR(32) NOT NULL,
    `change_qty` INT NOT NULL,
    `after_qty` INT NOT NULL,
    `ref_order_no` VARCHAR(64) DEFAULT '',
    `operator` VARCHAR(64) NOT NULL,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX `idx_warehouse_sku` (`warehouse_id`, `sku_code`),
    INDEX `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='库存流水表';

-- ==================== AI 会话 ====================

CREATE TABLE IF NOT EXISTS `ai_session` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `session_id` VARCHAR(64) NOT NULL UNIQUE,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `title` VARCHAR(256) DEFAULT '',
    `intent_tags` JSON,
    `message_count` INT DEFAULT 0,
    `result_type` TINYINT DEFAULT 0,
    `result_data` JSON,
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_user_id` (`user_id`),
    INDEX `idx_session_id` (`session_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='AI会话表';

CREATE TABLE IF NOT EXISTS `user_profile` (
    `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    `user_id` BIGINT UNSIGNED NOT NULL UNIQUE,
    `preferred_providers` JSON,
    `frequent_addresses` JSON,
    `product_categories` JSON,
    `usage_habits` JSON,
    `embedding` JSON,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户AI画像表';
