package handlers

import (
	"awesomeProject/models"
	"awesomeProject/services"
	"net/http"
	"strconv"
	"strings"
	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	articleService *services.ArticleService
}

// NewArticleHandler ایجاد instance جدید از ArticleHandler
func NewArticleHandler() *ArticleHandler {
	return &ArticleHandler{
		articleService: services.NewArticleService(),
	}
}

// CreateArticle ایجاد مقاله جدید
func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	var req models.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	article := &models.Article{
		Title:    req.Title,
		Content:  req.Content,
		ImageURL: req.ImageURL,
		AuthorID: req.AuthorID,
	}
	
	if err := h.articleService.CreateArticle(article); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// دریافت مقاله کامل با اطلاعات نویسنده
	createdArticle, _ := h.articleService.GetArticleByID(article.ID)
	
	c.JSON(http.StatusCreated, gin.H{
		"message": "مقاله با موفقیت ایجاد شد",
		"article": h.convertToResponse(createdArticle),
	})
}

// GetArticle دریافت مقاله بر اساس ID
func (h *ArticleHandler) GetArticle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه مقاله نامعتبر"})
		return
	}
	
	article, err := h.articleService.GetArticleByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "مقاله یافت نشد"})
		return
	}
	
	c.JSON(http.StatusOK, h.convertToResponse(article))
}

// GetAllArticles دریافت تمام مقالات با pagination
func (h *ArticleHandler) GetAllArticles(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	// محدود کردن حداکثر تعداد در هر صفحه
	if limit > 50 {
		limit = 50
	}
	
	articles, total, err := h.articleService.GetAllArticles(page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت مقالات"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var articleResponses []models.ArticleResponse
	for _, article := range articles {
		articleResponses = append(articleResponses, h.convertToResponse(&article))
	}
	
	c.JSON(http.StatusOK, models.ArticleListResponse{
		Articles: articleResponses,
		Count:    len(articleResponses),
		Page:     page,
		Limit:    limit,
	})
}

// GetArticlesByAuthor دریافت مقالات بر اساس نویسنده
func (h *ArticleHandler) GetArticlesByAuthor(c *gin.Context) {
	authorIDStr := c.Param("author_id")
	authorID, err := strconv.ParseUint(authorIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه نویسنده نامعتبر"})
		return
	}
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	if limit > 50 {
		limit = 50
	}
	
	articles, total, err := h.articleService.GetArticlesByAuthor(uint(authorID), page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت مقالات"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var articleResponses []models.ArticleResponse
	for _, article := range articles {
		articleResponses = append(articleResponses, h.convertToResponse(&article))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"articles": articleResponses,
		"count":    len(articleResponses),
		"total":    total,
		"page":     page,
		"limit":    limit,
		"author_id": authorID,
	})
}

// SearchArticles جستجو در مقالات
func (h *ArticleHandler) SearchArticles(c *gin.Context) {
	query := c.Query("q")
	if strings.TrimSpace(query) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "پارامتر جستجو الزامی است"})
		return
	}
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	if limit > 50 {
		limit = 50
	}
	
	articles, total, err := h.articleService.SearchArticles(query, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در جستجو"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var articleResponses []models.ArticleResponse
	for _, article := range articles {
		articleResponses = append(articleResponses, h.convertToResponse(&article))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"articles": articleResponses,
		"count":    len(articleResponses),
		"total":    total,
		"page":     page,
		"limit":    limit,
		"query":    query,
	})
}

// UpdateArticle به‌روزرسانی مقاله
func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه مقاله نامعتبر"})
		return
	}
	
	// دریافت شناسه کاربر از JWT (در اینجا به صورت ساده از header دریافت می‌کنیم)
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
	
	var req models.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "داده‌های ورودی نامعتبر: " + err.Error()})
		return
	}
	
	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.ImageURL != "" {
		updates["image_url"] = req.ImageURL
	}
	
	if err := h.articleService.UpdateArticle(uint(id), uint(userID), updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "مقاله با موفقیت به‌روزرسانی شد"})
}

// DeleteArticle حذف مقاله
func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "شناسه مقاله نامعتبر"})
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
	
	if err := h.articleService.DeleteArticle(uint(id), uint(userID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "مقاله با موفقیت حذف شد"})
}

// GetRecentArticles دریافت آخرین مقالات
func (h *ArticleHandler) GetRecentArticles(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
	
	if limit > 20 {
		limit = 20
	}
	
	articles, err := h.articleService.GetRecentArticles(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت مقالات"})
		return
	}
	
	// تبدیل به فرمت پاسخ
	var articleResponses []models.ArticleResponse
	for _, article := range articles {
		articleResponses = append(articleResponses, h.convertToResponse(&article))
	}
	
	c.JSON(http.StatusOK, gin.H{
		"articles": articleResponses,
		"count":    len(articleResponses),
		"limit":    limit,
	})
}

// GetArticleStats دریافت آمار مقالات
func (h *ArticleHandler) GetArticleStats(c *gin.Context) {
	stats, err := h.articleService.GetArticleStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت آمار"})
		return
	}
	
	c.JSON(http.StatusOK, stats)
}

// convertToResponse تبدیل Article به ArticleResponse
func (h *ArticleHandler) convertToResponse(article *models.Article) models.ArticleResponse {
	return models.ArticleResponse{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		ImageURL:  article.ImageURL,
		AuthorID:  article.AuthorID,
		CreatedAt: article.CreatedAt,
		UpdatedAt: article.UpdatedAt,
		Author: models.AuthorInfo{
			ID:    article.Author.ID,
			Name:  article.Author.Name,
			Email: article.Author.Email,
			Role:  string(article.Author.Role),
		},
	}
}
