CREATE TABLE oa_onboarding_cases (
  id VARCHAR(32) PRIMARY KEY,
  case_no VARCHAR(32) NOT NULL UNIQUE,
  status VARCHAR(24) NOT NULL DEFAULT 'draft',
  candidate_name VARCHAR(64) NOT NULL,
  mobile VARCHAR(32) NOT NULL,
  email VARCHAR(128),
  department_id BIGINT NOT NULL,
  team_id BIGINT NOT NULL DEFAULT 0,
  manager_id BIGINT NOT NULL DEFAULT 0,
  job_title VARCHAR(64) NOT NULL,
  job_level VARCHAR(32),
  employment_type VARCHAR(24) NOT NULL DEFAULT 'full_time',
  cost_center VARCHAR(64),
  planned_join_date DATE NOT NULL,
  actual_join_date DATE,
  probation_months TINYINT NOT NULL DEFAULT 3,
  account_provision_mode VARCHAR(24) NOT NULL DEFAULT 'auto',
  preset_roles_json JSON NOT NULL,
  preset_shop_ids_json JSON NOT NULL,
  offer_salary_json JSON NOT NULL,
  provision_result_json JSON,
  created_user_id BIGINT,
  created_by BIGINT NOT NULL,
  remark VARCHAR(512),
  version INT NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_status_join(status,planned_join_date),
  INDEX idx_dept(department_id,status),
  INDEX idx_mobile(mobile)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_onboarding_approval_steps (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  case_id VARCHAR(32) NOT NULL,
  step_no INT NOT NULL,
  node_name VARCHAR(64) NOT NULL,
  approver_id BIGINT NOT NULL,
  approver_role VARCHAR(32),
  status VARCHAR(16) NOT NULL DEFAULT 'waiting',
  comment VARCHAR(512),
  decided_at DATETIME,
  UNIQUE KEY uk_case_step(case_id,step_no),
  INDEX idx_approver_status(approver_id,status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_onboarding_checklists (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  case_id VARCHAR(32) NOT NULL,
  item_key VARCHAR(32) NOT NULL,
  label VARCHAR(64) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'pending',
  owner_role VARCHAR(32) NOT NULL,
  completed_by BIGINT,
  completed_at DATETIME,
  note VARCHAR(256),
  UNIQUE KEY uk_case_item(case_id,item_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_employee_archives (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id BIGINT UNIQUE,
  onboarding_case_id VARCHAR(32) UNIQUE,
  gender VARCHAR(16),
  birth_date DATE,
  id_type VARCHAR(24) NOT NULL DEFAULT '身份证',
  id_number_enc VARBINARY(512),
  id_number_hash CHAR(64),
  id_number_masked VARCHAR(64),
  hukou_type VARCHAR(32),
  native_place VARCHAR(64),
  current_address VARCHAR(256),
  education VARCHAR(32),
  school VARCHAR(128),
  major VARCHAR(128),
  graduation_date DATE,
  previous_company VARCHAR(128),
  bank_name VARCHAR(64),
  bank_branch VARCHAR(128),
  bank_account_enc VARBINARY(512),
  bank_account_masked VARCHAR(64),
  social_security_city VARCHAR(32),
  housing_fund_city VARCHAR(32),
  emergency_name VARCHAR(64),
  emergency_relation VARCHAR(32),
  emergency_phone VARCHAR(32),
  documents_json JSON NOT NULL,
  version INT NOT NULL DEFAULT 1,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_id_hash(id_number_hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_employee_contracts (
  id VARCHAR(32) PRIMARY KEY,
  user_id BIGINT,
  onboarding_case_id VARCHAR(32),
  contract_no VARCHAR(64) NOT NULL UNIQUE,
  seq_no INT NOT NULL DEFAULT 1,
  legal_entity VARCHAR(128) NOT NULL,
  contract_type VARCHAR(24) NOT NULL,
  status VARCHAR(16) NOT NULL DEFAULT 'draft',
  start_date DATE NOT NULL,
  end_date DATE,
  probation_end_date DATE,
  signed_date DATE,
  attachments_json JSON NOT NULL,
  remark VARCHAR(512),
  version INT NOT NULL DEFAULT 1,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY uk_user_seq(user_id,seq_no),
  UNIQUE KEY uk_case_contract(onboarding_case_id),
  INDEX idx_end_status(status,end_date),
  INDEX idx_prob_status(status,probation_end_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_employee_compensations (
  id VARCHAR(32) PRIMARY KEY,
  user_id BIGINT NOT NULL,
  effective_date DATE NOT NULL,
  end_date DATE,
  source_type VARCHAR(24) NOT NULL,
  source_ref_id VARCHAR(64),
  pay_mode VARCHAR(32) NOT NULL,
  probation_base_cents BIGINT NOT NULL DEFAULT 0,
  regular_base_cents BIGINT NOT NULL DEFAULT 0,
  position_allowance_cents BIGINT NOT NULL DEFAULT 0,
  performance_target_cents BIGINT NOT NULL DEFAULT 0,
  meal_transport_cents BIGINT NOT NULL DEFAULT 0,
  social_security_base_cents BIGINT NOT NULL DEFAULT 0,
  housing_fund_base_cents BIGINT NOT NULL DEFAULT 0,
  housing_fund_rate_bp INT NOT NULL DEFAULT 500,
  variable_rule VARCHAR(512),
  status VARCHAR(16) NOT NULL DEFAULT 'active',
  note VARCHAR(512),
  operator_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_user_eff(user_id,status,effective_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_hr_provision_presets (
  id VARCHAR(32) PRIMARY KEY,
  name VARCHAR(64) NOT NULL,
  department_name VARCHAR(64) NOT NULL,
  job_title_pattern VARCHAR(64) NOT NULL,
  default_roles_json JSON NOT NULL,
  default_modules_json JSON NOT NULL,
  default_im_groups_json JSON NOT NULL,
  username_rule VARCHAR(32) NOT NULL DEFAULT 'pinyin',
  enabled BOOLEAN NOT NULL DEFAULT TRUE,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_hr_sensitive_views (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  archive_id BIGINT NOT NULL,
  viewer_id BIGINT NOT NULL,
  viewed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_archive(archive_id,viewed_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_hr_reminder_receipts (
  event_key VARCHAR(150) NOT NULL,
  user_id BIGINT NOT NULL,
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY(event_key,user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE oa_hr_case_numbers (
  case_day DATE PRIMARY KEY,
  last_number INT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

ALTER TABLE users ADD COLUMN must_change_password BOOLEAN NOT NULL DEFAULT FALSE;

INSERT INTO auth_permissions(code,module,name,risk_level) VALUES
  ('people.onboarding.view','people','查看入职','high'),
  ('people.onboarding.manage','people','办理入职','high'),
  ('people.onboarding.approve','people','审批入职','high'),
  ('people.archive.sensitive','people','查看敏感档案','high'),
  ('people.contract.manage','people','管理合同','high'),
  ('people.compensation.view','people','查看薪酬','high'),
  ('people.compensation.manage','people','调整薪酬','high'),
  ('people.account.provision','people','开通账号','high');

INSERT INTO auth_role_permissions(role_id,permission_code)
SELECT r.id,p.code FROM auth_roles r JOIN auth_permissions p ON
  (r.code='department_admin' AND p.code IN ('people.onboarding.view','people.onboarding.approve')) OR
  (r.code='hr' AND p.code IN ('people.onboarding.view','people.onboarding.manage','people.onboarding.approve','people.contract.manage','people.compensation.view')) OR
  (r.code='hr_admin' AND p.code IN ('people.onboarding.view','people.onboarding.manage','people.onboarding.approve','people.archive.sensitive','people.contract.manage','people.compensation.view','people.compensation.manage')) OR
  (r.code='admin' AND p.code IN ('people.onboarding.view','people.onboarding.manage','people.contract.manage','people.account.provision')) OR
  (r.code='general_manager' AND p.code IN ('people.onboarding.approve','people.compensation.manage')) OR
  (r.code='legal' AND p.code IN ('people.contract.manage')) OR
  (r.code='finance' AND p.code IN ('people.compensation.view')) OR
  (r.code='cashier' AND p.code IN ('people.archive.sensitive','people.compensation.view')) OR
  (r.code='it' AND p.code IN ('people.account.provision'))
WHERE r.archived_at IS NULL;

-- ROLLBACK-BEGIN
DELETE FROM auth_role_permissions WHERE permission_code IN ('people.onboarding.view','people.onboarding.manage','people.onboarding.approve','people.archive.sensitive','people.contract.manage','people.compensation.view','people.compensation.manage','people.account.provision');
DELETE FROM auth_permissions WHERE code IN ('people.onboarding.view','people.onboarding.manage','people.onboarding.approve','people.archive.sensitive','people.contract.manage','people.compensation.view','people.compensation.manage','people.account.provision');
ALTER TABLE users DROP COLUMN must_change_password;
DROP TABLE IF EXISTS oa_hr_case_numbers;
DROP TABLE IF EXISTS oa_hr_reminder_receipts;
DROP TABLE IF EXISTS oa_hr_sensitive_views;
DROP TABLE IF EXISTS oa_hr_provision_presets;
DROP TABLE IF EXISTS oa_employee_compensations;
DROP TABLE IF EXISTS oa_employee_contracts;
DROP TABLE IF EXISTS oa_employee_archives;
DROP TABLE IF EXISTS oa_onboarding_checklists;
DROP TABLE IF EXISTS oa_onboarding_approval_steps;
DROP TABLE IF EXISTS oa_onboarding_cases;
-- ROLLBACK-END
