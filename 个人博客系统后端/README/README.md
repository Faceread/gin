1.下载依赖

```
go get gorm.io/gorm
go get gorm.io/driver/mysql
go mod tidy
```

2.运行项目

```
go run main.go
```

3.示例请求

​	1. 用户注册

```
POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123","email":"test@example.com"}'
```



**响应（201 Created）：**

json

```
{"message":"user created"}
```



### 2. 用户登录

```
POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'
```



**响应（200 OK）：**

json

```
{"token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}
```



### 3. 创建文章（需认证）

```
POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{"title":"我的文章","content":"这是我的第一篇文章"}'
```



### 4. 获取所有文章（公开）

```
GET http://localhost:8080/api/posts
```



### 5. 更新文章（需认证）

```
PUT http://localhost:8080/api/posts/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{"title":"新标题","content":"新内容"}'
```



### 6. 删除文章（需认证）

```
DELETE http://localhost:8080/api/posts/1 \
  -H "Authorization: Bearer <your_token>"
```



### 7. 发表评论（需认证）

```
POST http://localhost:8080/api/comments/post/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{"content":"很棒的文章！"}'
```



### 8. 获取文章评论（公开）

```
GET http://localhost:8080/api/comments/post/1
```



## 🧪 接口测试截图

用户注册

![image-20260618133852435](./images/image-20260618133852435.png)

用户登录

![image-20260618134414673](./images/image-20260618134414673.png)

创建文章（需认证）

![image-20260618135040272](./images/image-20260618135040272.png)

获取所有文章信息

![image-20260618135929920](./images/image-20260618135929920.png)

更新文章信息（需认证）![image-20260618140101618](./images/image-20260618140101618.png)

删除文章（需认证）

![image-20260618140224631](./images/image-20260618140224631.png)

发表评论（需认证）

![image-20260618140517772](./images/image-20260618140517772.png)

获取文章的评论

![image-20260618140616046](./images/image-20260618140616046.png)