package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Posts []Post `json:"posts"`
}

type Post struct {
	gorm.Model
	UserID uint   `json:"user_id"`
	User   User   `json:"author" gorm:"foreignKey:UserID"` // Allows you to see who wrote the post
	Title  string `json:"title"`
	Body   string `json:"body"`
	Comments []Comment `json:"comments"`
}

type Comment struct {
	gorm.Model
	UserID uint `json:"user_id"`
	PostID uint `json:"post_id"`
	User   User   `json:"author" gorm:"foreignKey:UserID"` // Allows you to see who wrote the post
	Content string `json:"content"`
	
}

type CommentRequest struct {
	PostID uint `json:"post_id"`
	Content string `json:"content"`
}