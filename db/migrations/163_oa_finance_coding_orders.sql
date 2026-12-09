-- Additive OA indexes. Existing financial records are not reclassified.
CREATE TABLE IF NOT EXISTS oa_office_document_coding (
  document_id CHAR(32) NOT NULL,
  line_no SMALLINT UNSIGNED NOT NULL,
  l1_category VARCHAR(80) NOT NULL,
  l2_category VARCHAR(80) NOT NULL,
  shop_id VARCHAR(128) NOT NULL,
  site_warehouse VARCHAR(128) NOT NULL,
  amount_cents BIGINT NOT NULL,
  PRIMARY KEY (document_id,line_no),
  KEY ix_finance_category (l1_category,l2_category,document_id),
  KEY ix_finance_shop (shop_id,document_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS oa_office_document_orders (
  document_id CHAR(32) NOT NULL,
  online_order_no VARCHAR(64) COLLATE utf8mb4_bin NOT NULL,
  order_id VARCHAR(64) NOT NULL,
  shop_id VARCHAR(128) NOT NULL,
  platform VARCHAR(64) NOT NULL,
  link_purpose VARCHAR(32) NOT NULL,
  order_amount_cents BIGINT NULL,
  linked_amount_cents BIGINT NULL,
  is_brush BOOLEAN NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (document_id,online_order_no),
  KEY ix_finance_link (online_order_no,shop_id,document_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
