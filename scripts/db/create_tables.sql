-- 检查并删除neauim数据库（如果存在）
DROP DATABASE IF EXISTS neauim;

-- 创建neauim数据库
CREATE DATABASE neauim CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- 切换到neauim数据库
USE neauim;

-- 创建user_info表
DROP TABLE IF EXISTS `user_info`;
CREATE TABLE `user_info` (
                             `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增主键',
                             `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
                             `user_name` VARCHAR(255) NOT NULL COMMENT '用户名',
                             `password` VARCHAR(255) NOT NULL COMMENT '密码',
                             `email` VARCHAR(255) NOT NULL COMMENT '邮箱',
                             `sex` TINYINT NOT NULL DEFAULT 0 COMMENT '性别(0:未知,1:男,2:女)',
                             `avatar` VARCHAR(255) NOT NULL DEFAULT 'statics/avatar/default/avatar.jpg',
                             `admin` TINYINT NOT NULL DEFAULT 0 COMMENT '是否为管理员(0:否,1:是)',
                             `friend_ids` VARCHAR(255) COMMENT '好友ID列表',
                             `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
                             `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
                             `deleted_at` DATETIME(3) DEFAULT NULL COMMENT '删除时间',
                             PRIMARY KEY (`id`),
                             UNIQUE KEY `idx_user_id` (`user_id`),
                             UNIQUE KEY `idx_email` (`email`),
                             KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户信息表';

-- 创建user_friend表
DROP TABLE IF EXISTS `user_friend`;
CREATE TABLE `user_friend` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    `user_id` BIGINT UNSIGNED NOT NULL,
    `friend_id` BIGINT UNSIGNED NOT NULL,
    `status` TINYINT NOT NULL DEFAULT 0 COMMENT '0:未添加，1:已添加，2:拉黑',
    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    `deleted_at` DATETIME DEFAULT NULL,
    KEY `idx_user_id` (`user_id`),
    KEY `idx_friend_id` (`friend_id`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 创建group_info表
DROP TABLE IF EXISTS `group_info`;
CREATE TABLE `group_info` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '自增主键',
    `group_id` BIGINT UNSIGNED NOT NULL COMMENT '群ID',
    `group_name` VARCHAR(255) NOT NULL COMMENT '群名称',
    `owner_id` BIGINT UNSIGNED NOT NULL COMMENT '群主用户ID',
    `avatar` VARCHAR(255) DEFAULT NULL COMMENT '群头像',
    `notice` VARCHAR(512) DEFAULT NULL COMMENT '群公告',
    `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `deleted_at` DATETIME(3) DEFAULT NULL COMMENT '删除时间',
    UNIQUE KEY `idx_group_id` (`group_id`),
    KEY `idx_owner_id` (`owner_id`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='群信息表';

-- 创建group_member表
DROP TABLE IF EXISTS `group_member`;
CREATE TABLE `group_member` (
    `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '自增主键',
    `group_id` BIGINT UNSIGNED NOT NULL COMMENT '群ID',
    `user_id` BIGINT UNSIGNED NOT NULL COMMENT '成员用户ID',
    `role` TINYINT NOT NULL DEFAULT 0 COMMENT '成员角色(0:普通成员,1:管理员,2:群主)',
    `join_time` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '加入时间',
    `mute` TINYINT NOT NULL DEFAULT 0 COMMENT '是否被禁言(0:否,1:是)',
    `deleted_at` DATETIME(3) DEFAULT NULL COMMENT '删除时间',
    UNIQUE KEY `idx_group_user` (`group_id`, `user_id`),
    KEY `idx_group_id` (`group_id`),
    KEY `idx_user_id` (`user_id`),
    KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='群成员表';