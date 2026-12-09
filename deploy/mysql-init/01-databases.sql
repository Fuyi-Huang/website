-- 仅创建各服务的独立数据库；表结构由各服务启动时通过 pkg/migrate（goose）版本化迁移创建。
CREATE DATABASE IF NOT EXISTS `guard_dog_sso`  DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS `my_plan_step`   DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE DATABASE IF NOT EXISTS `website_portal` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
