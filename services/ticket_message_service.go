package services

import (
	"awesomeProject/database"
	"awesomeProject/models"
	"errors"
	"time"
	"gorm.io/gorm"
)

type TicketMessageService struct {
	db *gorm.DB
}

// NewTicketMessageService ایجاد instance جدید از TicketMessageService
func NewTicketMessageService() *TicketMessageService {
	return &TicketMessageService{
		db: database.GetDB(),
	}
}

// CreateTicketMessage ایجاد پیام جدید در تیکت
func (s *TicketMessageService) CreateTicketMessage(message *models.TicketMessage) error {
	// بررسی وجود تیکت
	var ticket models.Ticket
	if err := s.db.First(&ticket, message.TicketID).Error; err != nil {
		return errors.New("تیکت یافت نشد")
	}
	
	// بررسی وجود فرستنده
	var sender models.User
	if err := s.db.First(&sender, message.SenderID).Error; err != nil {
		return errors.New("فرستنده یافت نشد")
	}
	
	// بررسی دسترسی فرستنده به تیکت
	if ticket.UserID != message.SenderID && 
	   (ticket.AgentID == nil || *ticket.AgentID != message.SenderID) && 
	   !sender.CanAccessAdmin() {
		return errors.New("شما دسترسی ارسال پیام در این تیکت را ندارید")
	}
	
	// تنظیم زمان ایجاد
	message.CreatedAt = time.Now()
	message.UpdatedAt = time.Now()
	
	// ذخیره در پایگاه داده
	if err := s.db.Create(message).Error; err != nil {
		return err
	}
	
	// به‌روزرسانی زمان آخرین فعالیت تیکت
	s.db.Model(&ticket).Update("updated_at", time.Now())
	
	return nil
}

// GetTicketMessageByID دریافت پیام بر اساس ID
func (s *TicketMessageService) GetTicketMessageByID(id uint) (*models.TicketMessage, error) {
	var message models.TicketMessage
	err := s.db.Preload("Ticket").Preload("Sender").First(&message, id).Error
	if err != nil {
		return nil, err
	}
	return &message, nil
}

// GetMessagesByTicket دریافت پیام‌های یک تیکت با pagination
func (s *TicketMessageService) GetMessagesByTicket(ticketID uint, page, limit int) ([]models.TicketMessage, int64, error) {
	var messages []models.TicketMessage
	var total int64
	
	// شمارش کل پیام‌های تیکت
	s.db.Model(&models.TicketMessage{}).Where("ticket_id = ?", ticketID).Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت پیام‌ها با pagination
	err := s.db.Preload("Sender").
		Where("ticket_id = ?", ticketID).
		Order("created_at ASC"). // پیام‌های قدیمی‌تر اول
		Offset(offset).
		Limit(limit).
		Find(&messages).Error
	
	return messages, total, err
}

// GetMessagesByUser دریافت پیام‌های کاربر در تمام تیکت‌ها
func (s *TicketMessageService) GetMessagesByUser(userID uint, page, limit int) ([]models.TicketMessage, int64, error) {
	var messages []models.TicketMessage
	var total int64
	
	// شمارش کل پیام‌های کاربر
	s.db.Model(&models.TicketMessage{}).Where("sender_id = ?", userID).Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت پیام‌ها با pagination
	err := s.db.Preload("Ticket").Preload("Sender").
		Where("sender_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&messages).Error
	
	return messages, total, err
}

// GetRecentMessages دریافت آخرین پیام‌ها
func (s *TicketMessageService) GetRecentMessages(limit int) ([]models.TicketMessage, error) {
	var messages []models.TicketMessage
	err := s.db.Preload("Ticket").Preload("Sender").
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error
	
	return messages, err
}

// GetMessagesByDateRange دریافت پیام‌ها در بازه زمانی مشخص
func (s *TicketMessageService) GetMessagesByDateRange(startDate, endDate time.Time, page, limit int) ([]models.TicketMessage, int64, error) {
	var messages []models.TicketMessage
	var total int64
	
	// شمارش کل پیام‌ها در بازه زمانی
	s.db.Model(&models.TicketMessage{}).
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت پیام‌ها با pagination
	err := s.db.Preload("Ticket").Preload("Sender").
		Where("created_at BETWEEN ? AND ?", startDate, endDate).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&messages).Error
	
	return messages, total, err
}

// UpdateTicketMessage به‌روزرسانی پیام
func (s *TicketMessageService) UpdateTicketMessage(id uint, userID uint, updates map[string]interface{}) error {
	// بررسی وجود پیام
	var message models.TicketMessage
	if err := s.db.First(&message, id).Error; err != nil {
		return errors.New("پیام یافت نشد")
	}
	
	// بررسی دسترسی کاربر برای ویرایش
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// بررسی دسترسی ویرایش
	if !message.CanBeEdited(userID, user.Role) {
		return errors.New("شما دسترسی ویرایش این پیام را ندارید")
	}
	
	// بررسی جدید بودن پیام (فقط پیام‌های جدید قابل ویرایش)
	if !message.IsRecent() {
		return errors.New("فقط پیام‌های جدید (کمتر از 5 دقیقه) قابل ویرایش هستند")
	}
	
	// حذف فیلدهای غیرقابل تغییر
	delete(updates, "id")
	delete(updates, "ticket_id")
	delete(updates, "sender_id")
	delete(updates, "created_at")
	
	// تنظیم زمان به‌روزرسانی
	updates["updated_at"] = time.Now()
	
	return s.db.Model(&models.TicketMessage{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteTicketMessage حذف پیام
func (s *TicketMessageService) DeleteTicketMessage(id uint, userID uint) error {
	// بررسی وجود پیام
	var message models.TicketMessage
	if err := s.db.First(&message, id).Error; err != nil {
		return errors.New("پیام یافت نشد")
	}
	
	// بررسی دسترسی کاربر برای حذف
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// بررسی دسترسی حذف
	if !message.CanBeDeleted(userID, user.Role) {
		return errors.New("شما دسترسی حذف این پیام را ندارید")
	}
	
	return s.db.Delete(&models.TicketMessage{}, id).Error
}

// GetTicketMessageStats دریافت آمار پیام‌ها
func (s *TicketMessageService) GetTicketMessageStats() (*models.TicketMessageStats, error) {
	var stats models.TicketMessageStats
	
	// شمارش کل پیام‌ها
	s.db.Model(&models.TicketMessage{}).Count(&stats.TotalMessages)
	
	// شمارش پیام‌های امروز
	today := time.Now().Truncate(24 * time.Hour)
	tomorrow := today.Add(24 * time.Hour)
	s.db.Model(&models.TicketMessage{}).
		Where("created_at >= ? AND created_at < ?", today, tomorrow).
		Count(&stats.MessagesToday)
	
	// شمارش پیام‌های این هفته
	weekStart := time.Now().Truncate(24 * time.Hour).AddDate(0, 0, -int(time.Now().Weekday()))
	s.db.Model(&models.TicketMessage{}).
		Where("created_at >= ?", weekStart).
		Count(&stats.MessagesThisWeek)
	
	// شمارش پیام‌های این ماه
	monthStart := time.Now().Truncate(24 * time.Hour).AddDate(0, 0, -time.Now().Day()+1)
	s.db.Model(&models.TicketMessage{}).
		Where("created_at >= ?", monthStart).
		Count(&stats.MessagesThisMonth)
	
	return &stats, nil
}

// GetMessagesByTicketWithUserAccess دریافت پیام‌های تیکت با بررسی دسترسی کاربر
func (s *TicketMessageService) GetMessagesByTicketWithUserAccess(ticketID uint, userID uint, page, limit int) ([]models.TicketMessage, int64, error) {
	// بررسی دسترسی کاربر به تیکت
	var ticket models.Ticket
	if err := s.db.First(&ticket, ticketID).Error; err != nil {
		return nil, 0, errors.New("تیکت یافت نشد")
	}
	
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, 0, errors.New("کاربر یافت نشد")
	}
	
	// بررسی دسترسی
	if ticket.UserID != userID && 
	   (ticket.AgentID == nil || *ticket.AgentID != userID) && 
	   !user.CanAccessAdmin() {
		return nil, 0, errors.New("شما دسترسی مشاهده این تیکت را ندارید")
	}
	
	// دریافت پیام‌ها
	return s.GetMessagesByTicket(ticketID, page, limit)
}

// SearchMessages جستجو در پیام‌ها
func (s *TicketMessageService) SearchMessages(query string, page, limit int) ([]models.TicketMessage, int64, error) {
	var messages []models.TicketMessage
	var total int64
	
	searchQuery := "%" + query + "%"
	
	// شمارش کل نتایج جستجو
	s.db.Model(&models.TicketMessage{}).
		Where("message LIKE ?", searchQuery).
		Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت نتایج جستجو با pagination
	err := s.db.Preload("Ticket").Preload("Sender").
		Where("message LIKE ?", searchQuery).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&messages).Error
	
	return messages, total, err
}
