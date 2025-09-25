package handlers

import (
	"awesomeProject/models"
	"awesomeProject/services"
	"net/http"
	"strconv"
	"strings"
	"time"
	"github.com/gin-gonic/gin"
)

type TicketMessageHandler struct {
	ticketMessageService *services.TicketMessageService
}

// NewTicketMessageHandler ایجاد instance جدید از TicketMessageHandler
func NewTicketMessageHandler() *TicketMessageHandler {
	return &TicketMessageHandler{
		ticketMessageService: services.NewTicketMessageService(),
	}
}

// CreateTicketMessage ایجاد پیام جدید در تیکت
func (h *TicketMessageHandler) CreateTicketMessage(c *gin.Context) {
	var req models.CreateTicketMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	message := &models.TicketMessage{
		TicketID:      req.TicketID,
		SenderID:      req.SenderID,
		Message:       req.Message,
		AttachmentURL: &req.AttachmentURL,
	}
	
	// اگر attachment_url خالی است، آن را null کن
	if req.AttachmentURL == "" {
		message.AttachmentURL = nil
	}
	
	if err := h.ticketMessageService.CreateTicketMessage(message); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// دریافت پیام کامل با اطلاعات فرستنده
	createdMessage, _ := h.ticketMessageService.GetTicketMessageByID(message.ID)
	
	c.JSON(http.StatusCreated, gin.H{
		"message": "پیام با موفقیت ارسال شد",
		"data":    h.convertToResponse(createdMessage),
	})
}

// GetTicketMessage دریافت پیام بر اساس ID
func (h *TicketMessageHandler) GetTicketMessage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه پیام نامعتبر"})
		return
	}
	
	message, err := h.ticketMessageService.GetTicketMessageByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "پیام یافت نشد"})
		return
	}
	
	c.JSON(http.StatusOK, h.convertToResponse(message))
}

// GetMessagesByTicket دریافت پیام‌های یک تیکت
func (h *TicketMessageHandler) GetMessagesByTicket(c *gin.Context) {
	ticketIDStr := c.Param("ticket_id")
	ticketID, err := strconv.ParseUint(ticketIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه تیکت نامعتبر"})
		return
	}
	
	// دریافت شناسه کاربر از JWT
	userIDStr := c.GetHeader("User-ID")
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "شناسه کاربر الزامی است"})
		return
	}
	
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	
	if limit > 100 {
		limit = 100
	}
	
	messages, total, err := h.ticketMessageService.GetMessagesByTicketWithUserAccess(uint(ticketID), uint(userID), page, limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var messageResponses []models.TicketMessageResponse
	for _, message := range messages {
		messageResponses = append(messageResponses, h.convertToResponse(&message))
	}
	
	c.JSON(http.StatusOK, models.TicketMessageListResponse{
		Messages: messageResponses,
		Count:    len(messageResponses),
		Page:     page,
		Limit:    limit,
		TicketID: uint(ticketID),
	})
}

// GetMessagesByUser دریافت پیام‌های کاربر
func (h *TicketMessageHandler) GetMessagesByUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	
	if limit > 100 {
		limit = 100
	}
	
	messages, total, err := h.ticketMessageService.GetMessagesByUser(uint(userID), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت پیام‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var messageResponses []models.TicketMessageResponse
	for _, message := range messages {
		messageResponses = append(messageResponses, h.convertToResponse(&message))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"messages": messageResponses,
		"count":    len(messageResponses),
		"total":    total,
		"page":     page,
		"limit":    limit,
		"user_id":  userID,
	})
}

// GetRecentMessages دریافت آخرین پیام‌ها
func (h *TicketMessageHandler) GetRecentMessages(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	if limit > 50 {
		limit = 50
	}
	
	messages, err := h.ticketMessageService.GetRecentMessages(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت پیام‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var messageResponses []models.TicketMessageResponse
	for _, message := range messages {
		messageResponses = append(messageResponses, h.convertToResponse(&message))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"messages": messageResponses,
		"count":    len(messageResponses),
		"limit":    limit,
	})
}

// GetMessagesByDateRange دریافت پیام‌ها در بازه زمانی
func (h *TicketMessageHandler) GetMessagesByDateRange(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")
	
	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "پارامترهای start_date و end_date الزامی هستند"})
		return
	}
	
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "فرمت start_date نامعتبر است (YYYY-MM-DD)"})
		return
	}
	
	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "فرمت end_date نامعتبر است (YYYY-MM-DD)"})
		return
	}
	
	// اضافه کردن زمان به انتهای روز
	endDate = endDate.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	
	if limit > 100 {
		limit = 100
	}
	
	messages, total, err := h.ticketMessageService.GetMessagesByDateRange(startDate, endDate, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت پیام‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var messageResponses []models.TicketMessageResponse
	for _, message := range messages {
		messageResponses = append(messageResponses, h.convertToResponse(&message))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"messages":   messageResponses,
		"count":      len(messageResponses),
		"total":      total,
		"page":       page,
		"limit":      limit,
		"start_date": startDateStr,
		"end_date":   endDateStr,
	})
}

// UpdateTicketMessage به‌روزرسانی پیام
func (h *TicketMessageHandler) UpdateTicketMessage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه پیام نامعتبر"})
		return
	}
	
	// دریافت شناسه کاربر از JWT
	userIDStr := c.GetHeader("User-ID")
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "شناسه کاربر الزامی است"})
		return
	}
	
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	var req models.UpdateTicketMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	updates := make(map[string]interface{})
	if req.Message != "" {
		updates["message"] = req.Message
	}
	if req.AttachmentURL != "" {
		updates["attachment_url"] = req.AttachmentURL
	}
	
	if err := h.ticketMessageService.UpdateTicketMessage(uint(id), uint(userID), updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "پیام با موفقیت به‌روزرسانی شد"})
}

// DeleteTicketMessage حذف پیام
func (h *TicketMessageHandler) DeleteTicketMessage(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه پیام نامعتبر"})
		return
	}
	
	// دریافت شناسه کاربر از JWT
	userIDStr := c.GetHeader("User-ID")
	if userIDStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "شناسه کاربر الزامی است"})
		return
	}
	
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	if err := h.ticketMessageService.DeleteTicketMessage(uint(id), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "پیام با موفقیت حذف شد"})
}

// GetTicketMessageStats دریافت آمار پیام‌ها
func (h *TicketMessageHandler) GetTicketMessageStats(c *gin.Context) {
	stats, err := h.ticketMessageService.GetTicketMessageStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت آمار"})
		return
	}
	
	c.JSON(http.StatusOK, stats)
}

// SearchMessages جستجو در پیام‌ها
func (h *TicketMessageHandler) SearchMessages(c *gin.Context) {
	query := c.Query("q")
	if strings.TrimSpace(query) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "پارامتر جستجو الزامی است"})
		return
	}
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	
	if limit > 100 {
		limit = 100
	}
	
	messages, total, err := h.ticketMessageService.SearchMessages(query, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در جستجو"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var messageResponses []models.TicketMessageResponse
	for _, message := range messages {
		messageResponses = append(messageResponses, h.convertToResponse(&message))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"messages": messageResponses,
		"count":    len(messageResponses),
		"total":    total,
		"page":     page,
		"limit":    limit,
		"query":    query,
	})
}

// convertToResponse تبدیل TicketMessage به TicketMessageResponse
func (h *TicketMessageHandler) convertToResponse(message *models.TicketMessage) models.TicketMessageResponse {
	return models.TicketMessageResponse{
		ID:            message.ID,
		TicketID:      message.TicketID,
		SenderID:      message.SenderID,
		Message:       message.Message,
		AttachmentURL: message.AttachmentURL,
		CreatedAt:     message.CreatedAt,
		UpdatedAt:     message.UpdatedAt,
		Sender: models.UserInfo{
			ID:    message.Sender.ID,
			Name:  message.Sender.Name,
			Email: message.Sender.Email,
			Role:  string(message.Sender.Role),
		},
	}
}
