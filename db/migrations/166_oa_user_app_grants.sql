-- Workbench app grants and data visibility. Legacy roles stay in place
-- and are bridged from these rows when an administrator saves a grant.
--
-- Required production MySQL grants for oa_formal_extension@172.19.0.1:
--   GRANT SELECT, INSERT, UPDATE, DELETE ON `jst_erp`.`oa_user_app_grants` TO `oa_formal_extension`@`172.19.0.1`;
--   GRANT SELECT, INSERT, UPDATE, DELETE ON `jst_erp`.`oa_user_data_visibility` TO `oa_formal_extension`@`172.19.0.1`;
--   GRANT SELECT, INSERT ON `jst_erp`.`oa_app_grant_events` TO `oa_formal_extension`@`172.19.0.1`;
--   GRANT SELECT (`source_type`, `source_ref_id`), INSERT (`source_type`, `source_ref_id`) ON `jst_erp`.`auth_user_role_assignments` TO `oa_formal_extension`@`172.19.0.1`;
--   GRANT SELECT, INSERT, UPDATE ON `jst_erp`.`app_memberships` TO `oa_formal_extension`@`172.19.0.1`;
--   GRANT SELECT (`user_id`, `settlement_visible`), UPDATE (`settlement_visible`, `updated_by`) ON `jst_erp`.`asset_workbench_profiles` TO `oa_formal_extension`@`172.19.0.1`;
--   FLUSH PRIVILEGES;

CREATE TABLE oa_user_app_grants (
  user_id BIGINT NOT NULL,
  app_code VARCHAR(64) NOT NULL,
  access_level VARCHAR(32) NOT NULL DEFAULT 'none',
  updated_by BIGINT NULL,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (user_id, app_code)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE oa_user_data_visibility (
  user_id BIGINT NOT NULL PRIMARY KEY,
  shop_scope_mode VARCHAR(16) NOT NULL DEFAULT 'assigned',
  can_view_cost TINYINT(1) NOT NULL DEFAULT 0,
  settlement_visible TINYINT(1) NOT NULL DEFAULT 1,
  people_scope VARCHAR(16) NOT NULL DEFAULT 'self',
  updated_by BIGINT NULL,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE oa_app_grant_events (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  actor_user_id BIGINT NOT NULL,
  target_user_id BIGINT NOT NULL,
  preset_code VARCHAR(64) NOT NULL DEFAULT '',
  before_json JSON NULL,
  after_json JSON NOT NULL,
  reason VARCHAR(255) NOT NULL DEFAULT '',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_target_created (target_user_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
