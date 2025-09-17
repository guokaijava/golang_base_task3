package main

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
)

// 进阶gorm
// 题目1：模型定义
//
//	假设你要开发一个博客系统，有以下几个实体： User （用户）、 Post （文章）、 Comment （评论）。
//		要求 ：
//			使用Gorm定义 User 、 Post 和 Comment 模型，其中 User 与 Post 是一对多关系（一个用户可以发布多篇文章）， Post 与 Comment 也是一对多关系（一篇文章可以有多个评论）。
//			编写Go代码，使用Gorm创建这些模型对应的数据库表。
//
// 题目2：关联查询
//
//	基于上述博客系统的模型定义。
//		要求 ：
//			编写Go代码，使用Gorm查询某个用户发布的所有文章及其对应的评论信息。
//			编写Go代码，使用Gorm查询评论数量最多的文章信息。
//
// 题目3：钩子函数
//
//	继续使用博客系统的模型。
//		要求 ：
//			为 Post 模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
//			为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。
var dbGorm *gorm.DB

func init() {
	var err error
	dbGorm, err = gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/gorm?charset=utf8mb4&parseTime=True&loc=Local"))
	if err != nil {
		fmt.Println(err)
		return
	}
}

type User struct {
	gorm.Model
	Username  string `gorm:"size:255;not null;unique"`
	Email     string `gorm:"size:255;not null;unique"`
	Password  string `gorm:"size:255;not null"`
	Posts     []Post `gorm:"foreignKey:UserID"`
	PostCount int
}
type Post struct {
	gorm.Model
	Title        string    `gorm:"size:255;not null"`
	Content      string    `gorm:"type:text;not null"`
	UserID       uint      `gorm:"not null"`
	Comments     []Comment `gorm:"foreignKey:PostID"`
	CommentCount int
	Status       string `gorm:"default:'有评论'"`
}
type Comment struct {
	gorm.Model
	Content string `gorm:"type:text;not null"`
	PostID  uint   `gorm:"not null"`
}

func f31() {
	dbGorm.AutoMigrate(&User{})
	dbGorm.AutoMigrate(&Post{})
	dbGorm.AutoMigrate(&Comment{})
	fmt.Println("数据库表创建成功！")
}

func f32() {
	// 1. 查询用户1的所有文章及评论
	userID := 1
	var user User
	err := dbGorm.Preload("Posts.Comments").First(&user, userID).Error
	if err != nil {
		log.Fatal("查询失败:", err)
	}
	fmt.Printf("\n用户 %d 的文章及评论:\n", userID)
	for _, post := range user.Posts {
		fmt.Printf("文章ID: %d, 标题: %s\n", post.ID, post.Title)
		for _, comment := range post.Comments {
			fmt.Printf("  - 评论ID: %d, 内容: %s\n", comment.ID, comment.Content)
		}
	}
	// 2.查询评论最多的文章
	var popularPost Post
	err = dbGorm.Model(&Post{}).
		Select("posts.*, COUNT(comments.id) as comment_count").
		Joins("LEFT JOIN comments ON comments.post_id = posts.id").
		Group("posts.id").
		Order("comment_count DESC").
		First(&popularPost).Error

	if err != nil {
		log.Fatal("查询失败:", err)
	}
	var commentCount int64
	dbGorm.Model(&Comment{}).Where("post_id = ?", popularPost.ID).Count(&commentCount)
	fmt.Printf("\n评论最多的文章: ID=%d, 标题=%s, 评论数=%d\n",
		popularPost.ID, popularPost.Title, commentCount)
}

func f33() {
	user := User{Username: "TestUser", Email: "test@example.com", Password: "123456"}
	dbGorm.Create(&user)

	post := Post{Title: "TestPost", Content: "Test content", UserID: user.ID}
	dbGorm.Create(&post)

	comment := &Comment{Content: "Test comment", PostID: post.ID}
	dbGorm.Create(&comment)

	// 删除评论触发钩子
	dbGorm.Delete(&comment)

	// 验证结果
	var updatedPost Post
	dbGorm.Where("id = ?", post.ID).First(&updatedPost)
	fmt.Printf("文章状态: %s\n", updatedPost.Status)

}
func (u *User) AfterCreate(tx *gorm.DB) (err error) {
	// 创建用户时初始化文章计数
	u.PostCount = 0
	return tx.Model(&u).UpdateColumn("post_count", u.PostCount).Error
}
func (p *Post) BeforeCreate(tx *gorm.DB) (err error) {
	// 创建文章前检查用户
	var user User
	if err = tx.Model(&User{}).Where("id = ?", p.UserID).First(&user).Error; err != nil {
		return
	}
	user.PostCount++
	return tx.Model(&user).UpdateColumn("post_count", user.PostCount).Error
}
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	var post Post
	if err := tx.Model(&Post{}).Where("id = ?", c.PostID).First(&post).Error; err != nil {
		return err
	}
	// 检查评论数量是否归零
	var commentCount int64
	if err := tx.Model(&Comment{}).Where("post_id = ?", c.PostID).Count(&commentCount).Error; err != nil {
		return err
	}
	fmt.Println("commentCount=", commentCount)
	if commentCount == 0 {
		post.Status = "无评论"
		return tx.Model(&post).UpdateColumn("status", post.Status).Error
	}
	return nil
}
