-- Website Portal 门户：子系统入口登记表

-- +goose Up
CREATE TABLE IF NOT EXISTS `portal_apps` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
  `code`          VARCHAR(64)     NOT NULL COMMENT '子系统编码，同时是 /<code>/ 前端路径与 /api/<code>/ 接口前缀',
  `name`          VARCHAR(64)     NOT NULL,
  `description`   VARCHAR(255)    NOT NULL DEFAULT '',
  `icon`          VARCHAR(64)     NOT NULL DEFAULT 'app-window' COMMENT 'lucide 图标名',
  `cover_url`     VARCHAR(512)    NOT NULL DEFAULT '',
  `entry_url`     VARCHAR(512)    NOT NULL COMMENT '/<code>/ 相对路径或白名单内的 https 地址',
  `open_mode`     VARCHAR(16)     NOT NULL DEFAULT 'self' COMMENT 'self | blank',
  `status`        VARCHAR(16)     NOT NULL DEFAULT 'online' COMMENT 'online | maintenance | coming_soon | offline',
  `visible_roles` JSON            NOT NULL COMMENT '[] 表示所有人可见',
  `badge`         VARCHAR(16)     NOT NULL DEFAULT '',
  `sort_order`    INT             NOT NULL DEFAULT 0,
  `created_at`    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  UNIQUE KEY `uk_portal_apps_code` (`code`),
  KEY `idx_portal_apps_sort` (`status`, `sort_order`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO `portal_apps`
  (`code`, `name`, `description`, `icon`, `entry_url`, `open_mode`, `status`, `visible_roles`, `badge`, `sort_order`)
VALUES
  ('my-plan-step', '步履印记', '个人旅行足迹地图与行程规划手账，记录去过的城市、规划下一站。', 'compass', '/my-plan-step/', 'self', 'online', JSON_ARRAY(), '', 10);

-- +goose Down
DROP TABLE IF EXISTS `portal_apps`;
