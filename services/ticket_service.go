package services

import (
	"awesomeProject/database"
	"awesomeProject/models"
	"errors"
	"time"
	"gorm.io/gorm"
)

type TicketService struct {
	db *gorm.DB
}

// NewTicketService ایجاد instance جدید از TicketService
func NewTicketService() *TicketService {
	return &TicketService{
		db: database.GetDB(),
	}
}

// CreateTicket ایجاد تیکت جدید
func (s *TicketService) CreateTicket(ticket *models.Ticket) error {
	// بررسی وجود کاربر
	var user models.User
	if err := s.db.First(&user, ticket.UserID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// تنظیم زمان ایجاد
	ticket.CreatedAt = time.Now()
	ticket.UpdatedAt = time.Now()
	ticket.Status = models.StatusOpen
	
	// ذخیره در پایگاه داده
	return s.db.Create(ticket).Error
}

// GetTicketByID دریافت تیکت بر اساس ID
func (s *TicketService) GetTicketByID(id uint) (*models.Ticket, error) {
	var ticket models.Ticket
	err := s.db.Preload("User").Preload("Agent").First(&ticket, id).Error
	if err != nil {
		return nil, err
	}
	return &ticket, nil
}

// GetAllTickets دریافت تمام تیکت‌ها با pagination
func (s *TicketService) GetAllTickets(page, limit int) ([]models.Ticket, int64, error) {
	var tickets []models.Ticket
	var total int64
	
	// شمارش کل تیکت‌ها
	s.db.Model(&models.Ticket{}).Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت تیکت‌ها با pagination
	err := s.db.Preload("User").Preload("Agent").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&tickets).Error
	
	return tickets, total, err
}

// GetTicketsByUser دریافت تیکت‌های کاربر
func (s *TicketService) GetTicketsByUser(userID uint, page, limit int) ([]models.Ticket, int64, error) {
	var tickets []models.Ticket
	var total int64
	
	// شمارش کل تیکت‌های کاربر
	s.db.Model(&models.Ticket{}).Where("user_id = ?", userID).Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت تیکت‌ها با pagination
	err := s.db.Preload("User").Preload("Agent").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&tickets).Error
	
	return tickets, total, err
}

// GetTicketsByAgent دریافت تیکت‌های کارشناس
func (s *TicketService) GetTicketsByAgent(agentID uint, page, limit int) ([]models.Ticket, int64, error) {
	var tickets []models.Ticket
	var total int64
	
	// شمارش کل تیکت‌های کارشناس
	s.db.Model(&models.Ticket{}).Where("agent_id = ?", agentID).Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت تیکت‌ها با pagination
	err := s.db.Preload("User").Preload("Agent").
		Where("agent_id = ?", agentID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&tickets).Error
	
	return tickets, total, err
}

// GetTicketsByStatus دریافت تیکت‌ها بر اساس وضعیت
func (s *TicketService) GetTicketsByStatus(status models.TicketStatus, page, limit int) ([]models.Ticket, int64, error) {
	var tickets []models.Ticket
	var total int64
	
	// شمارش کل تیکت‌ها با وضعیت مشخص
	s.db.Model(&models.Ticket{}).Where("status = ?", status).Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت تیکت‌ها با pagination
	err := s.db.Preload("User").Preload("Agent").
		Where("status = ?", status).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&tickets).Error
	
	return tickets, total, err
}

// GetUnassignedTickets دریافت تیکت‌های تخصیص نیافته
func (s *TicketService) GetUnassignedTickets(page, limit int) ([]models.Ticket, int64, error) {
	var tickets []models.Ticket
	var total int64
	
	// شمارش کل تیکت‌های تخصیص نیافته
	s.db.Model(&models.Ticket{}).Where("agent_id IS NULL").Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت تیکت‌ها با pagination
	err := s.db.Preload("User").Preload("Agent").
		Where("agent_id IS NULL").
		Order("created_at ASC"). // تیکت‌های قدیمی‌تر اولویت دارند
		Offset(offset).
		Limit(limit).
		Find(&tickets).Error
	
	return tickets, total, err
}

// UpdateTicket به‌روزرسانی تیکت
func (s *TicketService) UpdateTicket(id uint, userID uint, updates map[string]interface{}) error {
	// بررسی وجود تیکت
	var ticket models.Ticket
	if err := s.db.First(&ticket, id).Error; err != nil {
		return errors.New("تیکت یافت نشد")
	}
	
	// بررسی دسترسی کاربر برای ویرایش
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// فقط صاحب تیکت، کارشناس تخصیص یافته یا ادمین می‌تواند ویرایش کند
	if ticket.UserID != userID && (ticket.AgentID == nil || *ticket.AgentID != userID) && !user.CanAccessAdmin() {
		return errors.New("شما دسترسی ویرایش این تیکت را ندارید")
	}
	
	// حذف فیلدهای غیرقابل تغییر
	delete(updates, "id")
	delete(updates, "user_id")
	delete(updates, "created_at")
	
	// تنظیم زمان به‌روزرسانی
	updates["updated_at"] = time.Now()
	
	return s.db.Model(&models.Ticket{}).Where("id = ?", id).Updates(updates).Error
}

// AssignTicket تخصیص تیکت به کارشناس
func (s *TicketService) AssignTicket(ticketID uint, agentID uint, assignedBy uint) error {
	// بررسی وجود تیکت
	var ticket models.Ticket
	if err := s.db.First(&ticket, ticketID).Error; err != nil {
		return errors.New("تیکت یافت نشد")
	}
	
	// بررسی وجود کارشناس
	var agent models.User
	if err := s.db.First(&agent, agentID).Error; err != nil {
		return errors.New("کارشناس یافت نشد")
	}
	
	// بررسی نقش کارشناس
	if !agent.CanAccessAgent() {
		return errors.New("کاربر انتخاب شده کارشناس نیست")
	}
	
	// بررسی دسترسی کاربر تخصیص دهنده
	var assigner models.User
	if err := s.db.First(&assigner, assignedBy).Error; err != nil {
		return errors.New("کاربر تخصیص دهنده یافت نشد")
	}
	
	// فقط ادمین یا کارشناس می‌تواند تیکت تخصیص دهد
	if !assigner.CanAccessAgent() {
		return errors.New("شما دسترسی تخصیص تیکت را ندارید")
	}
	
	// بررسی وضعیت تیکت
	if ticket.Status != models.StatusOpen {
		return errors.New("فقط تیکت‌های باز قابل تخصیص هستند")
	}
	
	// تخصیص تیکت
	updates := map[string]interface{}{
		"agent_id":   agentID,
		"status":     models.StatusInProgress,
		"updated_at": time.Now(),
	}
	
	return s.db.Model(&models.Ticket{}).Where("id = ?", ticketID).Updates(updates).Error
}

// CloseTicket بستن تیکت
func (s *TicketService) CloseTicket(ticketID uint, userID uint) error {
	// بررسی وجود تیکت
	var ticket models.Ticket
	if err := s.db.First(&ticket, ticketID).Error; err != nil {
		return errors.New("تیکت یافت نشد")
	}
	
	// بررسی دسترسی کاربر
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// فقط کارشناس تخصیص یافته یا ادمین می‌تواند تیکت را ببندد
	if (ticket.AgentID == nil || *ticket.AgentID != userID) && !user.CanAccessAdmin() {
		return errors.New("شما دسترسی بستن این تیکت را ندارید")
	}
	
	// بررسی وضعیت تیکت
	if ticket.Status != models.StatusInProgress {
		return errors.New("فقط تیکت‌های در حال بررسی قابل بستن هستند")
	}
	
	// بستن تیکت
	updates := map[string]interface{}{
		"status":     models.StatusClosed,
		"updated_at": time.Now(),
	}
	
	return s.db.Model(&models.Ticket{}).Where("id = ?", ticketID).Updates(updates).Error
}

// ReopenTicket بازگشایی تیکت
func (s *TicketService) ReopenTicket(ticketID uint, userID uint) error {
	// بررسی وجود تیکت
	var ticket models.Ticket
	if err := s.db.First(&ticket, ticketID).Error; err != nil {
		return errors.New("تیکت یافت نشد")
	}
	
	// بررسی دسترسی کاربر
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// فقط صاحب تیکت، کارشناس تخصیص یافته یا ادمین می‌تواند تیکت را بازگشایی کند
	if ticket.UserID != userID && (ticket.AgentID == nil || *ticket.AgentID != userID) && !user.CanAccessAdmin() {
		return errors.New("شما دسترسی بازگشایی این تیکت را ندارید")
	}
	
	// بررسی وضعیت تیکت
	if ticket.Status != models.StatusClosed {
		return errors.New("فقط تیکت‌های بسته شده قابل بازگشایی هستند")
	}
	
	// بازگشایی تیکت
	updates := map[string]interface{}{
		"status":     models.StatusOpen,
		"updated_at": time.Now(),
	}
	
	return s.db.Model(&models.Ticket{}).Where("id = ?", ticketID).Updates(updates).Error
}

// DeleteTicket حذف تیکت
func (s *TicketService) DeleteTicket(id uint, userID uint) error {
	// بررسی وجود تیکت
	var ticket models.Ticket
	if err := s.db.First(&ticket, id).Error; err != nil {
		return errors.New("تیکت یافت نشد")
	}
	
	// بررسی دسترسی کاربر برای حذف
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// فقط صاحب تیکت یا ادمین می‌تواند حذف کند
	if ticket.UserID != userID && !user.CanAccessAdmin() {
		return errors.New("شما دسترسی حذف این تیکت را ندارید")
	}
	
	return s.db.Delete(&models.Ticket{}, id).Error
}

// GetTicketStats دریافت آمار تیکت‌ها
func (s *TicketService) GetTicketStats() (*models.TicketStats, error) {
	var stats models.TicketStats
	
	// شمارش کل تیکت‌ها
	s.db.Model(&models.Ticket{}).Count(&stats.TotalTickets)
	
	// شمارش تیکت‌های باز
	s.db.Model(&models.Ticket{}).Where("status = ?", models.StatusOpen).Count(&stats.OpenTickets)
	
	// شمارش تیکت‌های در حال بررسی
	s.db.Model(&models.Ticket{}).Where("status = ?", models.StatusInProgress).Count(&stats.InProgressTickets)
	
	// شمارش تیکت‌های بسته شده
	s.db.Model(&models.Ticket{}).Where("status = ?", models.StatusClosed).Count(&stats.ClosedTickets)
	
	// شمارش تیکت‌های تخصیص نیافته
	s.db.Model(&models.Ticket{}).Where("agent_id IS NULL").Count(&stats.UnassignedTickets)
	
	return &stats, nil
}

// GetRecentTickets دریافت آخرین تیکت‌ها
func (s *TicketService) GetRecentTickets(limit int) ([]models.Ticket, error) {
	var tickets []models.Ticket
	err := s.db.Preload("User").Preload("Agent").
		Order("created_at DESC").
		Limit(limit).
		Find(&tickets).Error
	
	return tickets, err
}
