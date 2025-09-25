package handlers

import (
	"awesomeProject/models"
	"awesomeProject/services"
	"net/http"
	"strconv"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type UserHandler struct {
	userService *services.UserService
}

// NewUserHandler ایجاد instance جدید از UserHandler
func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: services.NewUserService(),
	}
}

// CreateUserRequest ساختار درخواست ایجاد کاربر
type CreateUserRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role"`
}

// UpdateUserRequest ساختار درخواست به‌روزرسانی کاربر
type UpdateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email" binding:"omitempty,email"`
	Phone string `json:"phone"`
	Role  string `json:"role"`
}

// LoginRequest ساختار درخواست ورود
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// CreateUser ایجاد کاربر جدید
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	// تنظیم نقش پیش‌فرض
	role := models.RoleCustomer
	if req.Role != "" {
		role = models.UserRole(req.Role)
		if !role.IsValid() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "نقش نامعتبر"})
			return
		}
	}
	
	user := &models.User{
		Name:         req.Name,
		Email:        req.Email,
		Phone:        req.Phone,
		PasswordHash: req.Password,
		Role:         role,
	}
	
	if err := h.userService.CreateUser(user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// حذف رمز عبور از پاسخ
	user.PasswordHash = ""
	c.JSON(http.StatusCreated, gin.H{
		"message": "کاربر با موفقیت ایجاد شد",
		"user":    user,
	})
}

// GetUser دریافت کاربر بر اساس ID
func (h *UserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	user, err := h.userService.GetUserByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "کاربر یافت نشد"})
		return
	}
	
	// حذف رمز عبور از پاسخ
	user.PasswordHash = ""
	c.JSON(http.StatusOK, user)
}

// GetAllUsers دریافت تمام کاربران
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.userService.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت کاربران"})
		return
	}
	
	// حذف رمز عبور از تمام کاربران
	for i := range users {
		users[i].PasswordHash = ""
	}
	
	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"count": len(users),
	})
}

// GetUsersByRole دریافت کاربران بر اساس نقش
func (h *UserHandler) GetUsersByRole(c *gin.Context) {
	role := c.Param("role")
	userRole := models.UserRole(role)
	
	if !userRole.IsValid() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "نقش نامعتبر"})
		return
	}
	
	users, err := h.userService.GetUsersByRole(userRole)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت کاربران"})
		return
	}
	
	// حذف رمز عبور از تمام کاربران
	for i := range users {
		users[i].PasswordHash = ""
	}
	
	c.JSON(http.StatusOK, gin.H{
		"users": users,
		"count": len(users),
		"role":  role,
	})
}

// UpdateUser به‌روزرسانی اطلاعات کاربر
func (h *UserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Role != "" {
		role := models.UserRole(req.Role)
		if !role.IsValid() {
			c.JSON(http.StatusBadRequest, gin.H{"error": "نقش نامعتبر"})
			return
		}
		updates["role"] = role
	}
	
	if err := h.userService.UpdateUser(uint(id), updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "اطلاعات کاربر با موفقیت به‌روزرسانی شد"})
}

// DeleteUser حذف کاربر
func (h *UserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	if err := h.userService.DeleteUser(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در حذف کاربر"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "کاربر با موفقیت حذف شد"})
}

// Login ورود کاربر
func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	user, err := h.userService.GetUserByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ایمیل یا رمز عبور اشتباه است"})
		return
	}
	
	if !h.userService.VerifyPassword(user, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ایمیل یا رمز عبور اشتباه است"})
		return
	}
	
	// ایجاد JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	
	tokenString, err := token.SignedString([]byte("your-secret-key"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در ایجاد توکن"})
		return
	}
	
	// حذف رمز عبور از پاسخ
	user.PasswordHash = ""
	
	c.JSON(http.StatusOK, gin.H{
		"message": "ورود موفقیت‌آمیز",
		"token":   tokenString,
		"user":    user,
	})
}

// ChangePassword تغییر رمز عبور
func (h *UserHandler) ChangePassword(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه کاربر نامعتبر"})
		return
	}
	
	var req struct {
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	if err := h.userService.ChangePassword(uint(id), req.NewPassword); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "رمز عبور با موفقیت تغییر کرد"})
}
