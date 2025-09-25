package handlers

import (
	"awesomeProject/models"
	"awesomeProject/services"
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

type TicketHandler struct {
	ticketService *services.TicketService
}

// NewTicketHandler ایجاد instance جدید از TicketHandler
func NewTicketHandler() *TicketHandler {
	return &TicketHandler{
		ticketService: services.NewTicketService(),
	}
}

// CreateTicket ایجاد تیکت جدید
func (h *TicketHandler) CreateTicket(c *gin.Context) {
	var req models.CreateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	ticket := &models.Ticket{
		UserID:      req.UserID,
		Subject:     req.Subject,
		Description: req.Description,
	}
	
	if err := h.ticketService.CreateTicket(ticket); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// دریافت تیکت کامل با اطلاعات کاربر
	createdTicket, _ := h.ticketService.GetTicketByID(ticket.ID)
	
	c.JSON(http.StatusCreated, gin.H{
		"message": "تیکت با موفقیت ایجاد شد",
		"ticket":  h.convertToResponse(createdTicket),
	})
}

// GetTicket دریافت تیکت بر اساس ID
func (h *TicketHandler) GetTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه تیکت نامعتبر"})
		return
	}
	
	ticket, err := h.ticketService.GetTicketByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "تیکت یافت نشد"})
		return
	}
	
	c.JSON(http.StatusOK, h.convertToResponse(ticket))
}

// GetAllTickets دریافت تمام تیکت‌ها با pagination
func (h *TicketHandler) GetAllTickets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	// محدود کردن حداکثر تعداد در هر صفحه
	if limit > 50 {
		limit = 50
	}
	
	tickets, total, err := h.ticketService.GetAllTickets(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت تیکت‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var ticketResponses []models.TicketResponse
	for _, ticket := range tickets {
		ticketResponses = append(ticketResponses, h.convertToResponse(&ticket))
	}
	
	c.JSON(http.StatusOK, models.TicketListResponse{
		Tickets: ticketResponses,
		Count:   len(ticketResponses),
		Page:    page,
		Limit:   limit,
	})
}

// GetTicketsByUser دریافت تیکت‌های کاربر
func (h *TicketHandler) GetTicketsByUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	if limit > 50 {
		limit = 50
	}
	
	tickets, total, err := h.ticketService.GetTicketsByUser(uint(userID), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت تیکت‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var ticketResponses []models.TicketResponse
	for _, ticket := range tickets {
		ticketResponses = append(ticketResponses, h.convertToResponse(&ticket))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"tickets":  ticketResponses,
		"count":    len(ticketResponses),
		"total":    total,
		"page":     page,
		"limit":    limit,
		"user_id":  userID,
	})
}

// GetTicketsByAgent دریافت تیکت‌های کارشناس
func (h *TicketHandler) GetTicketsByAgent(c *gin.Context) {
	agentIDStr := c.Param("agent_id")
	agentID, err := strconv.ParseUint(agentIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کارشناس نامعتبر"})
		return
	}
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	if limit > 50 {
		limit = 50
	}
	
	tickets, total, err := h.ticketService.GetTicketsByAgent(uint(agentID), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت تیکت‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var ticketResponses []models.TicketResponse
	for _, ticket := range tickets {
		ticketResponses = append(ticketResponses, h.convertToResponse(&ticket))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"tickets":  ticketResponses,
		"count":    len(ticketResponses),
		"total":    total,
		"page":     page,
		"limit":    limit,
		"agent_id": agentID,
	})
}

// GetTicketsByStatus دریافت تیکت‌ها بر اساس وضعیت
func (h *TicketHandler) GetTicketsByStatus(c *gin.Context) {
	status := c.Param("status")
	ticketStatus := models.TicketStatus(status)
	
	if !ticketStatus.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "وضعیت نامعتبر"})
		return
	}
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	if limit > 50 {
		limit = 50
	}
	
	tickets, total, err := h.ticketService.GetTicketsByStatus(ticketStatus, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت تیکت‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var ticketResponses []models.TicketResponse
	for _, ticket := range tickets {
		ticketResponses = append(ticketResponses, h.convertToResponse(&ticket))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"tickets": ticketResponses,
		"count":   len(ticketResponses),
		"total":   total,
		"page":    page,
		"limit":   limit,
		"status":  status,
	})
}

// GetUnassignedTickets دریافت تیکت‌های تخصیص نیافته
func (h *TicketHandler) GetUnassignedTickets(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	if limit > 50 {
		limit = 50
	}
	
	tickets, total, err := h.ticketService.GetUnassignedTickets(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت تیکت‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var ticketResponses []models.TicketResponse
	for _, ticket := range tickets {
		ticketResponses = append(ticketResponses, h.convertToResponse(&ticket))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"tickets": ticketResponses,
		"count":   len(ticketResponses),
		"total":   total,
		"page":    page,
		"limit":   limit,
	})
}

// UpdateTicket به‌روزرسانی تیکت
func (h *TicketHandler) UpdateTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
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
	
	var req models.UpdateTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	updates := make(map[string]interface{})
	if req.Subject != "" {
		updates["subject"] = req.Subject
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Status != "" {
		if !req.Status.IsValid() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "وضعیت نامعتبر"})
			return
		}
		updates["status"] = req.Status
	}
	if req.AgentID != nil {
		updates["agent_id"] = *req.AgentID
	}
	
	if err := h.ticketService.UpdateTicket(uint(id), uint(userID), updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "تیکت با موفقیت به‌روزرسانی شد"})
}

// AssignTicket تخصیص تیکت به کارشناس
func (h *TicketHandler) AssignTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه تیکت نامعتبر"})
		return
	}
	
	// دریافت شناسه کاربر تخصیص دهنده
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
	
	var req models.AssignTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	if err := h.ticketService.AssignTicket(uint(id), req.AgentID, uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "تیکت با موفقیت تخصیص داده شد"})
}

// CloseTicket بستن تیکت
func (h *TicketHandler) CloseTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه تیکت نامعتبر"})
		return
	}
	
	// دریافت شناسه کاربر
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
	
	if err := h.ticketService.CloseTicket(uint(id), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "تیکت با موفقیت بسته شد"})
}

// ReopenTicket بازگشایی تیکت
func (h *TicketHandler) ReopenTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه تیکت نامعتبر"})
		return
	}
	
	// دریافت شناسه کاربر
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
	
	if err := h.ticketService.ReopenTicket(uint(id), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "تیکت با موفقیت بازگشایی شد"})
}

// DeleteTicket حذف تیکت
func (h *TicketHandler) DeleteTicket(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه تیکت نامعتبر"})
		return
	}
	
	// دریافت شناسه کاربر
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
	
	if err := h.ticketService.DeleteTicket(uint(id), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "تیکت با موفقیت حذف شد"})
}

// GetTicketStats دریافت آمار تیکت‌ها
func (h *TicketHandler) GetTicketStats(c *gin.Context) {
	stats, err := h.ticketService.GetTicketStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت آمار"})
		return
	}
	
	c.JSON(http.StatusOK, stats)
}

// GetRecentTickets دریافت آخرین تیکت‌ها
func (h *TicketHandler) GetRecentTickets(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	
	if limit > 20 {
		limit = 20
	}
	
	tickets, err := h.ticketService.GetRecentTickets(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت تیکت‌ها"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var ticketResponses []models.TicketResponse
	for _, ticket := range tickets {
		ticketResponses = append(ticketResponses, h.convertToResponse(&ticket))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"tickets": ticketResponses,
		"count":   len(ticketResponses),
		"limit":   limit,
	})
}

// convertToResponse تبدیل Ticket به TicketResponse
func (h *TicketHandler) convertToResponse(ticket *models.Ticket) models.TicketResponse {
	response := models.TicketResponse{
		ID:          ticket.ID,
		UserID:      ticket.UserID,
		AgentID:     ticket.AgentID,
		Subject:     ticket.Subject,
		Description: ticket.Description,
		Status:      ticket.Status,
		CreatedAt:   ticket.CreatedAt,
		UpdatedAt:   ticket.UpdatedAt,
		User: models.UserInfo{
			ID:    ticket.User.ID,
			Name:  ticket.User.Name,
			Email: ticket.User.Email,
			Role:  string(ticket.User.Role),
		},
	}
	
	// اگر کارشناس تخصیص یافته است، اطلاعاتش را اضافه کن
	if ticket.Agent != nil {
		response.Agent = &models.UserInfo{
			ID:    ticket.Agent.ID,
			Name:  ticket.Agent.Name,
			Email: ticket.Agent.Email,
			Role:  string(ticket.Agent.Role),
		}
	}
	
	return response
}
