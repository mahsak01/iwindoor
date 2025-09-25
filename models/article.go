package models

import (
	"time"
	"gorm.io/gorm"
)

// Article مدل مقاله/خبر
type Article struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	ImageURL  string    `json:"image_url" gorm:"type:varchar(500)"`
	AuthorID  uint      `json:"author_id" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// ارتباط با جدول users
	Author User `json:"author" gorm:"foreignKey:AuthorID;references:ID"`
}

// TableName نام جدول در پایگاه داده
func (Article) TableName() string {
	return "articles"
}

// ArticleResponse ساختار پاسخ برای نمایش مقاله با اطلاعات نویسنده
type ArticleResponse struct {
	ID        uint      `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	ImageURL  string    `json:"image_url"`
	AuthorID  uint      `json:"author_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Author    AuthorInfo `json:"author"`
}

// AuthorInfo اطلاعات خلاصه نویسنده
type AuthorInfo struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// CreateArticleRequest ساختار درخواست ایجاد مقاله
type CreateArticleRequest struct {
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
	ImageURL string `json:"image_url"`
	AuthorID uint   `json:"author_id" binding:"required"`
}

// UpdateArticleRequest ساختار درخواست به‌روزرسانی مقاله
type UpdateArticleRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	ImageURL string `json:"image_url"`
}

// ArticleListResponse ساختار پاسخ برای لیست مقالات
type ArticleListResponse struct {
	Articles []ArticleResponse `json:"articles"`
	Count    int               `json:"count"`
	Page     int               `json:"page"`
	Limit    int               `json:"limit"`
}
