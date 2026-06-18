-- sql测试数据
-- 插入用户
INSERT INTO users (name, email, created_at, updated_at) VALUES 
('张三', 'zhangsan@example.com', NOW(), NOW()),
('李四', 'lisi@example.com', NOW(), NOW());

-- 插入文章 (假设用户 id 为 1 和 2)
INSERT INTO posts (title, content, user_id, created_at, updated_at) VALUES 
('Go语言入门指南', '这是关于Go语言的基础教程，适合初学者。', 1, NOW(), NOW()),
('GORM 使用技巧', '分享一些在使用GORM时的实用技巧和最佳实践。', 1, NOW(), NOW()),
('MySQL 性能优化', '详解索引、查询优化和配置调优。', 2, NOW(), NOW());

-- 插入评论 (假设文章 id 为 1,2,3)
INSERT INTO comments (content, post_id, created_at, updated_at) VALUES 
('写得很好，清晰易懂！', 1, NOW(), NOW()),
('期待更多高级内容。', 1, NOW(), NOW()),
('非常实用，已收藏！', 3, NOW(), NOW());