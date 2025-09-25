package models

import (
	"time"
	"gorm.io/gorm"
)

// TicketMessage مدل پیام داخل تیکت
type TicketMessage struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	TicketID      uint      `json:"ticket_id" gorm:"not null"`
	SenderID      uint      `json:"sender_id" gorm:"not null"`
	Message       string    `json:"message" gorm:"type:text;not null"`
	AttachmentURL *string   `json:"attachment_url" gorm:"type:varchar(500);null"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
	
	// ارتباط با جداول دیگر
	Ticket Ticket `json:"ticket" gorm:"foreignKey:TicketID;references:ID"`
	Sender User   `json:"sender" gorm:"foreignKey:SenderID;references:ID"`
}

// TableName نام جدول در پایگاه داده
func (TicketMessage) TableName() string {
	return "ticket_messages"
}

// TicketMessageResponse ساختار پاسخ برای نمایش پیام با اطلاعات فرستنده
type TicketMessageResponse struct {
	ID            uint      `json:"id"`
	TicketID      uint      `json:"ticket_id"`
	SenderID      uint      `json:"sender_id"`
	Message       string    `json:"message"`
	AttachmentURL *string   `json:"attachment_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	Sender        UserInfo  `json:"sender"`
}

// CreateTicketMessageRequest ساختار درخواست ایجاد پیام
type CreateTicketMessageRequest struct {
	TicketID      uint   `json:"ticket_id" binding:"required"`
	SenderID      uint   `json:"sender_id" binding:"required"`
	Message       string `json:"message" binding:"required"`
	AttachmentURL string `json:"attachment_url"`
}

// UpdateTicketMessageRequest ساختار درخواست به‌روزرسانی پیام
type UpdateTicketMessageRequest struct {
	Message       string `json:"message"`
	AttachmentURL string `json:"attachment_url"`
}

// TicketMessageListResponse ساختار پاسخ برای لیست پیام‌ها
type TicketMessageListResponse struct {
	Messages []TicketMessageResponse `json:"messages"`
	Count    int                     `json:"count"`
	Page     int                     `json:"page"`
	Limit    int                     `json:"limit"`
	TicketID uint                    `json:"ticket_id"`
}

// TicketMessageStats آمار پیام‌های تیکت
type TicketMessageStats struct {
	TotalMessages    int64 `json:"total_messages"`
	MessagesToday    int64 `json:"messages_today"`
	MessagesThisWeek int64 `json:"messages_this_week"`
	MessagesThisMonth int64 `json:"messages_this_month"`
}

// CanBeEdited بررسی امکان ویرایش پیام
func (tm *TicketMessage) CanBeEdited(userID uint, userRole UserRole) bool {
	// فقط فرستنده پیام یا ادمین می‌تواند ویرایش کند
	return tm.SenderID == userID || userRole == RoleAdmin
}

// CanBeDeleted بررسی امکان حذف پیام
func (tm *TicketMessage) CanBeDeleted(userID uint, userRole UserRole) bool {
	// فقط فرستنده پیام یا ادمین می‌تواند حذف کند
	return tm.SenderID == userID || userRole == RoleAdmin
}

// IsRecent بررسی جدید بودن پیام (کمتر از 5 دقیقه)
func (tm *TicketMessage) IsRecent() bool {
	return time.Since(tm.CreatedAt) < 5*time.Minute
}
