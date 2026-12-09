CREATE TABLE IF NOT EXISTS im_groups (
    conversation_id BIGINT NOT NULL PRIMARY KEY,
    owner_id BIGINT NOT NULL,
    name VARCHAR(240) NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_group_members (
    conversation_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    history_start_seq BIGINT NOT NULL,
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (conversation_id,user_id),
    KEY im_groups_by_user (user_id,conversation_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_conversation_state (
    conversation_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    read_seq BIGINT NOT NULL DEFAULT 0,
    pinned BOOLEAN NOT NULL DEFAULT FALSE,
    muted BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (conversation_id,user_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_pinned_messages (
    conversation_id BIGINT NOT NULL PRIMARY KEY,
    message_seq BIGINT NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_message_details (
    conversation_id BIGINT NOT NULL,
    message_seq BIGINT NOT NULL,
    request_hash BINARY(32) NOT NULL,
    reply_to BIGINT NOT NULL DEFAULT 0,
    forwarded_from VARCHAR(255) NOT NULL DEFAULT '',
    asset_id BIGINT NOT NULL DEFAULT 0,
    asset_name VARCHAR(255) NOT NULL DEFAULT '',
    edited_at DATETIME(6) NULL,
    revoked BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (conversation_id,message_seq)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS im_message_changes (
    conversation_id BIGINT NOT NULL,
    seq BIGINT NOT NULL,
    message_seq BIGINT NOT NULL,
    created_at DATETIME(6) NOT NULL,
    PRIMARY KEY (conversation_id,seq),
    KEY im_change_expiration (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
