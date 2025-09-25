package models

import (
	"time"
	"gorm.io/gorm"
)

// TicketStatus نوع وضعیت تیکت
type TicketStatus string

const (
	StatusOpen       TicketStatus = "open"        // باز
	StatusInProgress TicketStatus = "in_progress" // در حال بررسی
	StatusClosed     TicketStatus = "closed"      // بسته شده
)

// Ticket مدل تیکت/پشتیبانی
type Ticket struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	UserID      uint         `json:"user_id" gorm:"not null"`
	AgentID     *uint        `json:"agent_id" gorm:"null"` // nullable
	Subject     string       `json:"subject" gorm:"not null"`
	Description string       `json:"description" gorm:"type:text;not null"`
	Status      TicketStatus `json:"status" gorm:"not null;default:'open'"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	
	// ارتباط با جدول users
	User  User  `json:"user" gorm:"foreignKey:UserID;references:ID"`
	Agent *User `json:"agent" gorm:"foreignKey:AgentID;references:ID"`
}

// TableName نام جدول در پایگاه داده
func (Ticket) TableName() string {
	return "tickets"
}

// TicketResponse ساختار پاسخ برای نمایش تیکت با اطلاعات کاربر و کارشناس
type TicketResponse struct {
	ID          uint         `json:"id"`
	UserID      uint         `json:"user_id"`
	AgentID     *uint        `json:"agent_id"`
	Subject     string       `json:"subject"`
	Description string       `json:"description"`
	Status      TicketStatus `json:"status"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
	User        UserInfo     `json:"user"`
	Agent       *UserInfo    `json:"agent"`
}

// UserInfo اطلاعات خلاصه کاربر
type UserInfo struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

// CreateTicketRequest ساختار درخواست ایجاد تیکت
type CreateTicketRequest struct {
	Subject     string `json:"subject" binding:"required"`
	Description string `json:"description" binding:"required"`
	UserID      uint   `json:"user_id" binding:"required"`
}

// UpdateTicketRequest ساختار درخواست به‌روزرسانی تیکت
type UpdateTicketRequest struct {
	Subject     string       `json:"subject"`
	Description string       `json:"description"`
	Status      TicketStatus `json:"status"`
	AgentID     *uint        `json:"agent_id"`
}

// AssignTicketRequest ساختار درخواست تخصیص تیکت به کارشناس
type AssignTicketRequest struct {
	AgentID uint `json:"agent_id" binding:"required"`
}

// TicketListResponse ساختار پاسخ برای لیست تیکت‌ها
type TicketListResponse struct {
	Tickets []TicketResponse `json:"tickets"`
	Count   int              `json:"count"`
	Page    int              `json:"page"`
	Limit   int              `json:"limit"`
}

// TicketStats آمار تیکت‌ها
type TicketStats struct {
	TotalTickets    int64 `json:"total_tickets"`
	OpenTickets     int64 `json:"open_tickets"`
	InProgressTickets int64 `json:"in_progress_tickets"`
	ClosedTickets   int64 `json:"closed_tickets"`
	UnassignedTickets int64 `json:"unassigned_tickets"`
}

// IsValidStatus بررسی معتبر بودن وضعیت
func (s TicketStatus) IsValid() bool {
	return s == StatusOpen || s == StatusInProgress || s == StatusClosed
}

// CanBeAssigned بررسی امکان تخصیص تیکت
func (t *Ticket) CanBeAssigned() bool {
	return t.Status == StatusOpen && t.AgentID == nil
}

// CanBeClosed بررسی امکان بستن تیکت
func (t *Ticket) CanBeClosed() bool {
	return t.Status == StatusInProgress
}

// CanBeReopened بررسی امکان بازگشایی تیکت
func (t *Ticket) CanBeReopened() bool {
	return t.Status == StatusClosed
}
