package services

import (
	"awesomeProject/database"
	"awesomeProject/models"
	"errors"
	"time"
	"gorm.io/gorm"
)

type ArticleService struct {
	db *gorm.DB
}

// NewArticleService ایجاد instance جدید از ArticleService
func NewArticleService() *ArticleService {
	return &ArticleService{
		db: database.GetDB(),
	}
}

// CreateArticle ایجاد مقاله جدید
func (s *ArticleService) CreateArticle(article *models.Article) error {
	// بررسی وجود نویسنده
	var author models.User
	if err := s.db.First(&author, article.AuthorID).Error; err != nil {
		return errors.New("نویسنده یافت نشد")
	}
	
	// بررسی دسترسی نویسنده برای ایجاد مقاله
	if !author.CanAccessAgent() {
		return errors.New("فقط کارشناسان و ادمین‌ها می‌توانند مقاله ایجاد کنند")
	}
	
	// تنظیم زمان ایجاد
	article.CreatedAt = time.Now()
	article.UpdatedAt = time.Now()
	
	// ذخیره در پایگاه داده
	return s.db.Create(article).Error
}

// GetArticleByID دریافت مقاله بر اساس ID
func (s *ArticleService) GetArticleByID(id uint) (*models.Article, error) {
	var article models.Article
	err := s.db.Preload("Author").First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// GetAllArticles دریافت تمام مقالات با pagination
func (s *ArticleService) GetAllArticles(page, limit int) ([]models.Article, int64, error) {
	var articles []models.Article
	var total int64
	
	// شمارش کل مقالات
	s.db.Model(&models.Article{}).Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت مقالات با pagination
	err := s.db.Preload("Author").
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&articles).Error
	
	return articles, total, err
}

// GetArticlesByAuthor دریافت مقالات بر اساس نویسنده
func (s *ArticleService) GetArticlesByAuthor(authorID uint, page, limit int) ([]models.Article, int64, error) {
	var articles []models.Article
	var total int64
	
	// شمارش کل مقالات نویسنده
	s.db.Model(&models.Article{}).Where("author_id = ?", authorID).Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت مقالات با pagination
	err := s.db.Preload("Author").
		Where("author_id = ?", authorID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&articles).Error
	
	return articles, total, err
}

// SearchArticles جستجو در مقالات
func (s *ArticleService) SearchArticles(query string, page, limit int) ([]models.Article, int64, error) {
	var articles []models.Article
	var total int64
	
	searchQuery := "%" + query + "%"
	
	// شمارش کل نتایج جستجو
	s.db.Model(&models.Article{}).
		Where("title LIKE ? OR content LIKE ?", searchQuery, searchQuery).
		Count(&total)
	
	// محاسبه offset
	offset := (page - 1) * limit
	
	// دریافت نتایج جستجو با pagination
	err := s.db.Preload("Author").
		Where("title LIKE ? OR content LIKE ?", searchQuery, searchQuery).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&articles).Error
	
	return articles, total, err
}

// UpdateArticle به‌روزرسانی مقاله
func (s *ArticleService) UpdateArticle(id uint, userID uint, updates map[string]interface{}) error {
	// بررسی وجود مقاله
	var article models.Article
	if err := s.db.First(&article, id).Error; err != nil {
		return errors.New("مقاله یافت نشد")
	}
	
	// بررسی دسترسی کاربر برای ویرایش
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// فقط نویسنده مقاله یا ادمین می‌تواند ویرایش کند
	if article.AuthorID != userID && !user.CanAccessAdmin() {
		return errors.New("شما دسترسی ویرایش این مقاله را ندارید")
	}
	
	// حذف فیلدهای غیرقابل تغییر
	delete(updates, "id")
	delete(updates, "author_id")
	delete(updates, "created_at")
	
	// تنظیم زمان به‌روزرسانی
	updates["updated_at"] = time.Now()
	
	return s.db.Model(&models.Article{}).Where("id = ?", id).Updates(updates).Error
}

// DeleteArticle حذف مقاله
func (s *ArticleService) DeleteArticle(id uint, userID uint) error {
	// بررسی وجود مقاله
	var article models.Article
	if err := s.db.First(&article, id).Error; err != nil {
		return errors.New("مقاله یافت نشد")
	}
	
	// بررسی دسترسی کاربر برای حذف
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("کاربر یافت نشد")
	}
	
	// فقط نویسنده مقاله یا ادمین می‌تواند حذف کند
	if article.AuthorID != userID && !user.CanAccessAdmin() {
		return errors.New("شما دسترسی حذف این مقاله را ندارید")
	}
	
	return s.db.Delete(&models.Article{}, id).Error
}

// GetRecentArticles دریافت آخرین مقالات
func (s *ArticleService) GetRecentArticles(limit int) ([]models.Article, error) {
	var articles []models.Article
	err := s.db.Preload("Author").
		Order("created_at DESC").
		Limit(limit).
		Find(&articles).Error
	
	return articles, err
}

// GetArticleStats دریافت آمار مقالات
func (s *ArticleService) GetArticleStats() (map[string]interface{}, error) {
	var totalArticles int64
	var totalAuthors int64
	
	// شمارش کل مقالات
	s.db.Model(&models.Article{}).Count(&totalArticles)
	
	// شمارش نویسندگان منحصر به فرد
	s.db.Model(&models.Article{}).Distinct("author_id").Count(&totalAuthors)
	
	// آخرین مقاله
	var lastArticle models.Article
	s.db.Preload("Author").Order("created_at DESC").First(&lastArticle)
	
	stats := map[string]interface{}{
		"total_articles": totalArticles,
		"total_authors":  totalAuthors,
		"last_article":   lastArticle,
	}
	
	return stats, nil
}
