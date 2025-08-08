CREATE TABLE IF NOT EXISTS `image` (
    `id` BIGINT(20) NOT NULL AUTO_INCREMENT PRIMARY KEY,
    `yweet_id` BIGINT(20) NOT NULL, 
    `content` TEXT,
    `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES user(id)
);