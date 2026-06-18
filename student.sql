-- 题目1：基本CRUD操作
DROP TABLE IF EXISTS students;
CREATE TABLE students (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(50),
    age INT,
    grade VARCHAR(50)
);
SELECT * from students
-- 1.编写SQL语句向 students 表中插入一条新记录，学生姓名为 "张三"，年龄为 20，年级为 "三年级"

INSERT INTO students (name, age, grade) VALUES ('张三', 20, '三年级');


-- 2. 编写SQL语句查询 students 表中所有年龄大于 18 岁的学生信息
SELECT * from students WHERE age >18

-- 3.编写SQL语句将 students 表中姓名为 "张三" 的学生年级更新为 "四年级"
UPDATE students SET grade = '四年级' WHERE `NAME` = '张三'

-- 4.编写SQL语句删除 students 表中年龄小于 15 岁的学生记录
INSERT INTO students  (name, age, grade) 
VALUES
('李四', 12, '一年级'),
('王五', 10, '一年级'),
('赵四', 14, '一年级');
SELECT * from students
DELETE FROM students WHERE age<15

-- 题目2：事务语句
-- 创建 accounts 表 
DROP TABLE IF EXISTS accounts;
CREATE TABLE accounts (
    id INT PRIMARY KEY,
    balance DECIMAL(18, 2) NOT NULL
);

-- 创建 transactions 表 
DROP TABLE IF EXISTS transactions;
CREATE TABLE transactions (
    id INT AUTO_INCREMENT PRIMARY KEY,
    from_account_id INT NOT NULL,
    to_account_id INT NOT NULL,
    amount DECIMAL(18, 2) NOT NULL,
    transaction_time DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 插入初始测试数据
INSERT INTO accounts VALUES (1, 500.00);
INSERT INTO accounts VALUES (2, 300.00);
SELECT * FROM accounts

START TRANSACTION;

-- 设置变量
SET @fromAccountId = 1;  -- 转出账户ID
SET @toAccountId = 2;    -- 转入账户ID
SET @amount = 100;       -- 转账金额

-- 检查转出账户余额
SELECT balance INTO @fromBalance FROM accounts WHERE id = @fromAccountId;

-- 检查账户是否存在和余额是否足够
SELECT 
    CASE 
        WHEN balance IS NULL THEN '转出账户不存在'
        WHEN balance < @amount THEN '余额不足'
        ELSE '转账可行'
    END AS check_result
FROM accounts 
WHERE id = @fromAccountId;

-- 扣除转出账户余额
UPDATE accounts SET balance = balance - @amount WHERE id = @fromAccountId;

-- 增加转入账户余额
UPDATE accounts SET balance = balance + @amount WHERE id = @toAccountId;

-- 记录转账信息
INSERT INTO transactions (from_account_id, to_account_id, amount)
VALUES (@fromAccountId, @toAccountId, @amount);

-- 提交事务
COMMIT;

SELECT '转账成功' AS result;




























