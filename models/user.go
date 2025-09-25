package models

import (
	"time"
	"gorm.io/gorm"
)

// UserRole نوع نقش کاربر
type UserRole string

const (
	RoleCustomer UserRole = "customer" // کاربر عمومی
	RoleAgent    UserRole = "agent"    // کارشناس
	RoleAdmin    UserRole = "admin"    // ادمین
)

// User مدل کاربر
type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"not null"`
	Email        string    `json:"email" gorm:"uniqueIndex;not null"`
	Phone        string    `json:"phone" gorm:"uniqueIndex"`
	PasswordHash string    `json:"-" gorm:"not null"` // - برای عدم نمایش در JSON
	Role         UserRole  `json:"role" gorm:"not null;default:'customer'"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

// TableName نام جدول در پایگاه داده
func (User) TableName() string {
	return "users"
}

// IsValidRole بررسی معتبر بودن نقش
func (r UserRole) IsValid() bool {
	return r == RoleCustomer || r == RoleAgent || r == RoleAdmin
}

// CanAccessAdmin بررسی دسترسی ادمین
func (u *User) CanAccessAdmin() bool {
	return u.Role == RoleAdmin
}

// CanAccessAgent بررسی دسترسی کارشناس
func (u *User) CanAccessAgent() bool {
	return u.Role == RoleAgent || u.Role == RoleAdmin
}
