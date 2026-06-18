package main

import (
	"testing"
	"time"

	"gorm.io/driver/mysql"
	_ "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type User struct {
	ID        uint   `gorm:"primarykey"`
	Name      string `gorm:"size:100;not null"`
	Email     string `gorm:"size:100;unique;not null"`
	PostCount int    `gorm:"default:0"` // 新增文章数量字段
	Posts     []Post `gorm:"foreignKey:UserID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Post struct {
	ID            uint      `gorm:"primarykey"`
	Title         string    `gorm:"size:200;not null"`
	Content       string    `gorm:"type:text"`
	CommentStatus string    `gorm:"size:20;default:'有评论'"` // 新增评论状态字段
	UserID        uint      `gorm:"not null"`
	User          User      `gorm:"foreignKey:UserID"`
	Comments      []Comment `gorm:"foreignKey:PostID"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
type Comment struct {
	ID        uint   `gorm:"primarykey"`
	Content   string `gorm:"type:text;not null"`
	PostID    uint   `gorm:"not null"`
	Post      Post   `gorm:"foreignKey:PostID"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// 为Post添加AfterCreate钩子
func (p *Post) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&User{}).Where("id = ?", p.UserID).
		Update("post_count", gorm.Expr("post_count + 1")).Error
}

func (c *Comment) AfterDelete(tx *gorm.DB) error {
	var commentCount int64
	tx.Model(&Comment{}).Where("post_id = ?", c.PostID).Count(&commentCount)

	if commentCount == 0 {
		return tx.Model(&Post{}).Where("id = ?", c.PostID).
			Update("comment_status", "无评论").Error
	}
	return nil
}
func TestPostHooks(t *testing.T) {
	dsn := "root:123456@tcp(127.0.0.1:3306)/student?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	db = db.Debug() // 开启调试

	// 删除旧表（可选，确保字段最新）
	db.Migrator().DropTable(&User{}, &Post{}, &Comment{})
	if err := db.AutoMigrate(&User{}, &Post{}, &Comment{}); err != nil {
		t.Fatal(err)
	}

	user := User{Name: "测试用户", Email: "test@example.com"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("创建用户失败: %v", err)
	}
	t.Logf("User ID: %d", user.ID)

	post := Post{Title: "测试文章", Content: "测试内容", UserID: user.ID}
	if err := db.Create(&post).Error; err != nil {
		t.Fatalf("创建文章失败: %v", err)
	}

	var updatedUser User
	db.First(&updatedUser, user.ID)
	if updatedUser.PostCount != 1 {
		t.Errorf("期望文章数量为1，实际为%d", updatedUser.PostCount)
	}
}
