-- MySQL 初始化脚本
CREATE DATABASE IF NOT EXISTS mydb CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

USE mydb;

-- 创建用户表（与 GORM 模型对应）
CREATE TABLE IF NOT EXISTS users (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(50) DEFAULT 'user',
    status TINYINT DEFAULT 1,
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    deleted_at DATETIME(3) NULL,
    INDEX idx_deleted_at (deleted_at),
    INDEX idx_username (username),
    INDEX idx_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 插入默认管理员用户（密码：admin123456 的 bcrypt 哈希）
INSERT IGNORE INTO users (username, name, email, password, role, status, created_at, updated_at)
VALUES (
    'admin',
    '超级管理员',
    'admin@admin.com',
    '$2a$10$w7/QDnCnHnQH1L3mJZkV/.eX5zrX7l8Q9H6kF5d3S2c1a0b9C8d7e',
    'admin',
    1,
    NOW(),
    NOW()
);