CREATE TABLE message_outbox (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 message_id CHAR(36) NOT NULL,
 priority ENUM('normal', 'express') NOT NULL,
 published_at DATETIME NULL,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 INDEX idx_message_outbox_pending (priority, published_at, id),
 CONSTRAINT fk_message_outbox_message
 FOREIGN KEY (message_id) REFERENCES messages(id)
) ENGINE=InnoDB;

ALTER TABLE message_outbox
ADD COLUMN locked_until DATETIME NULL,
ADD COLUMN locked_by CHAR(36) NULL;