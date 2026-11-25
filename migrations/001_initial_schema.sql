CREATE TABLE balances (
    user_id VARCHAR(64) PRIMARY KEY,
    credits BIGINT UNSIGNED NOT NULL DEFAULT 0,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE messages (
    id CHAR(36) PRIMARY KEY,
    user_id VARCHAR(64) NOT NULL,
    sender VARCHAR(20) NOT NULL,
    recipient VARCHAR(20) NOT NULL,
    body VARCHAR(160) NOT NULL,
    priority ENUM('normal', 'express') NOT NULL DEFAULT 'normal',
    status ENUM('queued', 'sent', 'failed') NOT NULL DEFAULT 'queued',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    operator_accepted_at DATETIME NULL,
    sla_deadline_at DATETIME NULL,
    INDEX idx_messages_user_created_at (user_id, created_at),
    INDEX idx_messages_priority_status (priority, status, id)
) ENGINE=InnoDB;