package services

import (
	"awesomeProject/database"
	"awesomeProject/models"
	"errors"
	"time"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserService struct {
	db *gorm.DB
}

// NewUserService ایجاد instance جدید از UserService
func NewUserService() *UserService {
	return &UserService{
		db: database.GetDB(),
	}
}

// CreateUser ایجاد کاربر جدید
func (s *UserService) CreateUser(user *models.User) error {
	// بررسی وجود ایمیل
	var existingUser models.User
	if err := s.db.Where("email = ?", user.Email).First(&existingUser).Error; err == nil {
		return errors.New("کاربری با این ایمیل قبلاً ثبت شده است")
	}
	
	// بررسی وجود شماره تلفن
	if user.Phone != "" {
		if err := s.db.Where("phone = ?", user.Phone).First(&existingUser).Error; err == nil {
			return errors.New("کاربری با این شماره تلفن قبلاً ثبت شده است")
		}
	}
	
	// هش کردن رمز عبور
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("خطا در هش کردن رمز عبور")
	}
	user.PasswordHash = string(hashedPassword)
	
	// تنظیم زمان ایجاد
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	
	// ذخیره در پایگاه داده
	return s.db.Create(user).Error
}

// GetUserByID دریافت کاربر بر اساس ID
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := s.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByEmail دریافت کاربر بر اساس ایمیل
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := s.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetAllUsers دریافت تمام کاربران
func (s *UserService) GetAllUsers() ([]models.User, error) {
	var users []models.User
	err := s.db.Find(&users).Error
	return users, err
}

// GetUsersByRole دریافت کاربران بر اساس نقش
func (s *UserService) GetUsersByRole(role models.UserRole) ([]models.User, error) {
	var users []models.User
	err := s.db.Where("role = ?", role).Find(&users).Error
	return users, err
}

// UpdateUser به‌روزرسانی اطلاعات کاربر
func (s *UserService) UpdateUser(id uint, updates map[string]interface{}) error {
	// حذف فیلدهای غیرقابل تغییر
	delete(updates, "id")
	delete(updates, "created_at")
	
	// اگر رمز عبور تغییر کرده، آن را هش کن
	if password, exists := updates["password_hash"]; exists {
		if passwordStr, ok := password.(string); ok {
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(passwordStr), bcrypt.DefaultCost)
			if err != nil {
				return errors.New("خطا در هش کردن رمز عبور")
			}
			updates["password_hash"] = string(hashedPassword)
		}
	}
	
	// تنظیم زمان به‌روزرسانی
	updates["updated_at"] = time.Now()
	
	return s.db.Model(&models.User{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteUser حذف کاربر
func (s *UserService) DeleteUser(id uint) error {
	return s.db.Delete(&models.User{}, id).Error
}

// VerifyPassword بررسی رمز عبور
func (s *UserService) VerifyPassword(user *models.User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	return err == nil
}

// ChangePassword تغییر رمز عبور
func (s *UserService) ChangePassword(id uint, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("خطا در هش کردن رمز عبور")
	}
	
	return s.db.Model(&models.User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"password_hash": string(hashedPassword),
		"updated_at":    time.Now(),
	}).Error
}
