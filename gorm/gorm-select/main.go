package main

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// User model
type User struct {
	ID        uint   `gorm:"primarykey"`
	Name      string `gorm:"size:100;not null"`
	Email     string `gorm:"size:100;unique;not null"`
	Posts     []Post `gorm:"foreignKey:UserID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Post model
type Post struct {
	ID        uint      `gorm:"primarykey"`
	Title     string    `gorm:"size:200;not null"`
	Content   string    `gorm:"type:text"`
	UserID    uint      `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID"`
	Comments  []Comment `gorm:"foreignKey:PostID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Comment model
type Comment struct {
	ID        uint   `gorm:"primarykey"`
	Content   string `gorm:"type:text;not null"`
	PostID    uint   `gorm:"not null"`
	Post      Post   `gorm:"foreignKey:PostID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// 接收评论数量
type PostWithCount struct {
	Post
	CommentCount int `gorm:"column:comment_count"`
}

// 编写Go代码，使用Gorm查询某个用户发布的所有文章及其对应的评论信息
func getUserPostsWithComments(db *gorm.DB, userID uint) (User, error) {
	var user User
	err := db.Preload("Posts.Comments").First(&user, userID).Error
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("用户: %s\n", user.Name)
	for _, post := range user.Posts {
		fmt.Printf(" 文章: %s\n", post.Title)
		for _, comment := range post.Comments {
			fmt.Printf(" 评论: %s\n", comment.Content)
		}
	}

	return user, nil
}

// 编写Go代码，使用Gorm查询评论数量最多的文章信息
func getMostCommentedPost(db *gorm.DB) (Post, error) {
	var result PostWithCount

	err := db.Model(&Post{}).
		Select("posts.*, COUNT(comments.id) as comment_count").
		Joins("LEFT JOIN comments ON posts.id = comments.post_id").
		Group("posts.id").
		Order("comment_count DESC").
		Limit(1).
		Scan(&result).Error

	if err != nil {
		return Post{}, err
	}
	return result.Post, nil
}

func main() {
	dsn := "root:123456@tcp(localhost:3306)/student?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	// 自动迁移表结构
	err = db.AutoMigrate(&User{}, &Post{}, &Comment{})
	if err != nil {
		log.Fatal(err)
	}

	log.Println("数据库表创建成功")

	//查询用户发布的所有文章及其对应的评论信息
	getUserPostsWithComments(db, 2)

	// 查询评论数量最多的文章
	post, err := getMostCommentedPost(db)
	if err != nil {
		log.Fatalf("查询失败: %v", err)
	}

	// 4. 输出结果
	if post.ID == 0 {
		fmt.Println("没有找到任何文章")
	} else {
		fmt.Printf("评论最多的文章: ID=%d, Title=%s\n", post.ID, post.Title)
	}
}
