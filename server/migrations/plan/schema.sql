CREATE DATABASE IF NOT EXISTS `my_plan_step`
  DEFAULT CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;

USE `my_plan_step`;

-- 1. 个人旅行者名片（按 SSO users.id 隔离）
CREATE TABLE IF NOT EXISTS `user_profiles` (
  `user_id`            BIGINT UNSIGNED  NOT NULL PRIMARY KEY,
  `name`               VARCHAR(64)      NOT NULL DEFAULT '远行者手账',
  `tagline`            VARCHAR(255)     NOT NULL DEFAULT '',
  `home_city`          VARCHAR(64)      NOT NULL DEFAULT '上海',
  `home_lat`           DOUBLE           NOT NULL DEFAULT 31.2304,
  `home_lng`           DOUBLE           NOT NULL DEFAULT 121.4737,
  `annual_goal_cities` INT              NOT NULL DEFAULT 6,
  `updated_at`         DATETIME(3)      NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 2. 已打卡足迹（按 user_id 隔离）
CREATE TABLE IF NOT EXISTS `visited_places` (
  `id`                VARCHAR(48)     NOT NULL PRIMARY KEY,
  `user_id`           BIGINT UNSIGNED NOT NULL DEFAULT 1,
  `city`              VARCHAR(64)     NOT NULL,
  `country`           VARCHAR(64)     NOT NULL,
  `country_code`      VARCHAR(8)      NOT NULL DEFAULT '',
  `continent`         VARCHAR(16)     NOT NULL,
  `lat`               DOUBLE          NOT NULL,
  `lng`               DOUBLE          NOT NULL,
  `start_date`        CHAR(10)        NOT NULL COMMENT 'YYYY-MM-DD',
  `end_date`          CHAR(10)        NOT NULL COMMENT 'YYYY-MM-DD',
  `days`              INT             NOT NULL DEFAULT 1,
  `rating`            TINYINT         NOT NULL DEFAULT 5 COMMENT '1-5',
  `companions`        VARCHAR(64)     NOT NULL DEFAULT '',
  `budget_spent`      INT             NULL,
  `cover_image`       VARCHAR(512)    NOT NULL DEFAULT '',
  `fallback_gradient` VARCHAR(255)    NOT NULL DEFAULT '',
  `artwork_theme`     VARCHAR(32)     NOT NULL DEFAULT 'dali',
  `tags`              JSON            NOT NULL,
  `summary`           VARCHAR(512)    NOT NULL DEFAULT '',
  `journal`           TEXT            NOT NULL,
  `highlights`        JSON            NOT NULL,
  `favorite_food`     VARCHAR(255)    NULL,
  `created_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX `idx_visited_user_date` (`user_id`, `start_date`),
  INDEX `idx_visited_user_continent` (`user_id`, `continent`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. 旅行计划主表（按 user_id 隔离）
CREATE TABLE IF NOT EXISTS `travel_plans` (
  `id`                VARCHAR(48)     NOT NULL PRIMARY KEY,
  `user_id`           BIGINT UNSIGNED NOT NULL DEFAULT 1,
  `title`             VARCHAR(128)    NOT NULL,
  `city`              VARCHAR(64)     NOT NULL,
  `country`           VARCHAR(64)     NOT NULL,
  `country_code`      VARCHAR(8)      NOT NULL DEFAULT '',
  `continent`         VARCHAR(16)     NOT NULL,
  `lat`               DOUBLE          NOT NULL,
  `lng`               DOUBLE          NOT NULL,
  `status`            VARCHAR(16)     NOT NULL DEFAULT 'planning' COMMENT 'upcoming | planning | wishlist',
  `target_date`       CHAR(10)        NULL COMMENT 'YYYY-MM-DD',
  `target_season`     VARCHAR(64)     NOT NULL DEFAULT '',
  `estimated_days`    INT             NOT NULL DEFAULT 5,
  `estimated_budget`  INT             NOT NULL DEFAULT 5000,
  `cover_image`       VARCHAR(512)    NOT NULL DEFAULT '',
  `fallback_gradient` VARCHAR(255)    NOT NULL DEFAULT '',
  `artwork_theme`     VARCHAR(32)     NOT NULL DEFAULT 'alps',
  `tags`              JSON            NOT NULL,
  `notes`             TEXT            NOT NULL,
  `created_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`        DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  INDEX `idx_plans_user_status` (`user_id`, `status`),
  INDEX `idx_plans_user_date` (`user_id`, `target_date`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. 行前准备清单子表
CREATE TABLE IF NOT EXISTS `plan_checklist_items` (
  `id`         VARCHAR(48)  NOT NULL PRIMARY KEY,
  `plan_id`    VARCHAR(48)  NOT NULL,
  `text`       VARCHAR(255) NOT NULL,
  `done`       TINYINT(1)   NOT NULL DEFAULT 0,
  `sort_order` INT          NOT NULL DEFAULT 0,
  INDEX `idx_checklist_plan_id` (`plan_id`),
  CONSTRAINT `fk_checklist_plan`
    FOREIGN KEY (`plan_id`) REFERENCES `travel_plans`(`id`)
    ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. 每日行程草案子表
CREATE TABLE IF NOT EXISTS `plan_itineraries` (
  `id`         VARCHAR(48)  NOT NULL PRIMARY KEY,
  `plan_id`    VARCHAR(48)  NOT NULL,
  `day`        INT          NOT NULL,
  `title`      VARCHAR(128) NOT NULL,
  `activities` JSON         NOT NULL,
  INDEX `idx_itinerary_plan_day` (`plan_id`, `day`),
  CONSTRAINT `fk_itinerary_plan`
    FOREIGN KEY (`plan_id`) REFERENCES `travel_plans`(`id`)
    ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
