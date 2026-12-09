CREATE TABLE IF NOT EXISTS im_chat_files (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    conversation_id BIGINT NOT NULL,
    uploader_id BIGINT NOT NULL,
    upload_key CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    storage_key VARCHAR(1024) NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(160) NOT NULL,
    file_size BIGINT NOT NULL,
    sha256 CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    created_at DATETIME(6) NOT NULL,
    UNIQUE KEY im_file_upload_idempotency (conversation_id,uploader_id,upload_key)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_message_payloads (
    conversation_id BIGINT NOT NULL,
    message_seq BIGINT NOT NULL,
    chat_file_id BIGINT NOT NULL DEFAULT 0,
    card_kind VARCHAR(16) NOT NULL DEFAULT '',
    card_id VARCHAR(120) NOT NULL DEFAULT '',
    card_title VARCHAR(255) NOT NULL DEFAULT '',
    PRIMARY KEY (conversation_id,message_seq),
    KEY im_payload_chat_file (chat_file_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
