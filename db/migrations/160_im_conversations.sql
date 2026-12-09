CREATE TABLE IF NOT EXISTS im_conversations (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    channel_key VARCHAR(160) NOT NULL UNIQUE,
    kind VARCHAR(16) NOT NULL,
    scope_id VARCHAR(100) NOT NULL DEFAULT '',
    direct_a BIGINT NULL,
    direct_b BIGINT NULL,
    last_seq BIGINT NOT NULL DEFAULT 0,
    KEY im_direct_a (direct_a),
    KEY im_direct_b (direct_b)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_invitations (
    conversation_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    history_start_seq BIGINT NOT NULL,
    expires_at DATETIME(6) NOT NULL,
    invited_by BIGINT NOT NULL,
    PRIMARY KEY (conversation_id,user_id),
    KEY im_invite_user (user_id,expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_messages (
    conversation_id BIGINT NOT NULL,
    seq BIGINT NOT NULL,
    sender_id BIGINT NOT NULL,
    sender_name VARCHAR(255) NOT NULL,
    client_msg_id CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    body TEXT NOT NULL,
    created_at DATETIME(6) NOT NULL,
    PRIMARY KEY (conversation_id,seq),
    UNIQUE KEY im_sender_idempotency (conversation_id,sender_id,client_msg_id),
    KEY im_expiration (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_outbox (
    id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    conversation_id BIGINT NOT NULL,
    created_at DATETIME(6) NOT NULL,
    attempts INT NOT NULL DEFAULT 0,
    ready_at DATETIME(6) NOT NULL,
    KEY im_outbox_ready (ready_at,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;


CREATE TABLE IF NOT EXISTS im_online (
    user_id BIGINT NOT NULL PRIMARY KEY,
    expires_at DATETIME(6) NOT NULL,
    KEY im_online_expiry (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_shop_stewards (
    shop_id VARCHAR(100) NOT NULL,
    user_id BIGINT NOT NULL,
    PRIMARY KEY (shop_id,user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
