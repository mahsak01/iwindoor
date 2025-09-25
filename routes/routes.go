package routes

import (
	"awesomeProject/handlers"
	"github.com/gin-gonic/gin"
)

// SetupRoutes تنظیم تمام route های API
func SetupRoutes() *gin.Engine {
	r := gin.Default()
	
	// ایجاد instance از handler ها
	userHandler := handlers.NewUserHandler()
	articleHandler := handlers.NewArticleHandler()
	ticketHandler := handlers.NewTicketHandler()
	ticketMessageHandler := handlers.NewTicketMessageHandler()
	
	// گروه‌بندی route های مربوط به کاربران
	api := r.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			// Route های عمومی
			users.POST("/register", userHandler.CreateUser)     // ثبت‌نام کاربر جدید
			users.POST("/login", userHandler.Login)             // ورود کاربر
			
			// Route های محافظت شده (نیاز به احراز هویت)
			users.GET("/", userHandler.GetAllUsers)                    // دریافت تمام کاربران
			users.GET("/role/:role", userHandler.GetUsersByRole)       // دریافت کاربران بر اساس نقش
			users.GET("/:id", userHandler.GetUser)                     // دریافت کاربر بر اساس ID
			users.PUT("/:id", userHandler.UpdateUser)                  // به‌روزرسانی اطلاعات کاربر
			users.DELETE("/:id", userHandler.DeleteUser)               // حذف کاربر
			users.PUT("/:id/password", userHandler.ChangePassword)     // تغییر رمز عبور
		}
		
		// گروه‌بندی route های مربوط به مقالات
		articles := api.Group("/articles")
		{
			// Route های عمومی
			articles.GET("/", articleHandler.GetAllArticles)                    // دریافت تمام مقالات
			articles.GET("/search", articleHandler.SearchArticles)              // جستجو در مقالات
			articles.GET("/recent", articleHandler.GetRecentArticles)           // دریافت آخرین مقالات
			articles.GET("/stats", articleHandler.GetArticleStats)              // دریافت آمار مقالات
			articles.GET("/:id", articleHandler.GetArticle)                     // دریافت مقاله بر اساس ID
			articles.GET("/author/:author_id", articleHandler.GetArticlesByAuthor) // دریافت مقالات نویسنده
			
			// Route های محافظت شده (نیاز به احراز هویت)
			articles.POST("/", articleHandler.CreateArticle)                    // ایجاد مقاله جدید
			articles.PUT("/:id", articleHandler.UpdateArticle)                  // به‌روزرسانی مقاله
			articles.DELETE("/:id", articleHandler.DeleteArticle)               // حذف مقاله
		}
		
		// گروه‌بندی route های مربوط به تیکت‌ها
		tickets := api.Group("/tickets")
		{
			// Route های عمومی
			tickets.GET("/", ticketHandler.GetAllTickets)                       // دریافت تمام تیکت‌ها
			tickets.GET("/stats", ticketHandler.GetTicketStats)                 // دریافت آمار تیکت‌ها
			tickets.GET("/recent", ticketHandler.GetRecentTickets)              // دریافت آخرین تیکت‌ها
			tickets.GET("/unassigned", ticketHandler.GetUnassignedTickets)      // دریافت تیکت‌های تخصیص نیافته
			tickets.GET("/status/:status", ticketHandler.GetTicketsByStatus)    // دریافت تیکت‌ها بر اساس وضعیت
			tickets.GET("/user/:user_id", ticketHandler.GetTicketsByUser)       // دریافت تیکت‌های کاربر
			tickets.GET("/agent/:agent_id", ticketHandler.GetTicketsByAgent)    // دریافت تیکت‌های کارشناس
			tickets.GET("/:id", ticketHandler.GetTicket)                        // دریافت تیکت بر اساس ID
			
			// Route های محافظت شده (نیاز به احراز هویت)
			tickets.POST("/", ticketHandler.CreateTicket)                       // ایجاد تیکت جدید
			tickets.PUT("/:id", ticketHandler.UpdateTicket)                     // به‌روزرسانی تیکت
			tickets.DELETE("/:id", ticketHandler.DeleteTicket)                  // حذف تیکت
			tickets.POST("/:id/assign", ticketHandler.AssignTicket)             // تخصیص تیکت به کارشناس
			tickets.POST("/:id/close", ticketHandler.CloseTicket)               // بستن تیکت
			tickets.POST("/:id/reopen", ticketHandler.ReopenTicket)             // بازگشایی تیکت
			
			// Route های مربوط به پیام‌های تیکت
			tickets.GET("/:ticket_id/messages", ticketMessageHandler.GetMessagesByTicket) // دریافت پیام‌های تیکت
			tickets.POST("/:ticket_id/messages", ticketMessageHandler.CreateTicketMessage) // ارسال پیام در تیکت
		}
		
		// گروه‌بندی route های مربوط به پیام‌های تیکت
		messages := api.Group("/messages")
		{
			// Route های عمومی
			messages.GET("/", ticketMessageHandler.GetRecentMessages)           // دریافت آخرین پیام‌ها
			messages.GET("/stats", ticketMessageHandler.GetTicketMessageStats)  // دریافت آمار پیام‌ها
			messages.GET("/search", ticketMessageHandler.SearchMessages)        // جستجو در پیام‌ها
			messages.GET("/date-range", ticketMessageHandler.GetMessagesByDateRange) // دریافت پیام‌ها در بازه زمانی
			messages.GET("/user/:user_id", ticketMessageHandler.GetMessagesByUser) // دریافت پیام‌های کاربر
			messages.GET("/:id", ticketMessageHandler.GetTicketMessage)         // دریافت پیام بر اساس ID
			
			// Route های محافظت شده (نیاز به احراز هویت)
			messages.PUT("/:id", ticketMessageHandler.UpdateTicketMessage)      // به‌روزرسانی پیام
			messages.DELETE("/:id", ticketMessageHandler.DeleteTicketMessage)   // حذف پیام
		}
	}
	
	// Route اصلی برای تست
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "سیستم مدیریت کاربران، مقالات، تیکت‌ها و پیام‌ها",
			"version": "1.0.0",
			"endpoints": gin.H{
				"users": gin.H{
					"register": "POST /api/v1/users/register",
					"login":    "POST /api/v1/users/login",
					"list":     "GET /api/v1/users",
					"get":      "GET /api/v1/users/:id",
					"by_role":  "GET /api/v1/users/role/:role",
				},
				"articles": gin.H{
					"list":     "GET /api/v1/articles",
					"get":      "GET /api/v1/articles/:id",
					"search":   "GET /api/v1/articles/search?q=query",
					"recent":   "GET /api/v1/articles/recent",
					"stats":    "GET /api/v1/articles/stats",
					"by_author": "GET /api/v1/articles/author/:author_id",
					"create":   "POST /api/v1/articles",
					"update":   "PUT /api/v1/articles/:id",
					"delete":   "DELETE /api/v1/articles/:id",
				},
				"tickets": gin.H{
					"list":        "GET /api/v1/tickets",
					"get":         "GET /api/v1/tickets/:id",
					"stats":       "GET /api/v1/tickets/stats",
					"recent":      "GET /api/v1/tickets/recent",
					"unassigned":  "GET /api/v1/tickets/unassigned",
					"by_status":   "GET /api/v1/tickets/status/:status",
					"by_user":     "GET /api/v1/tickets/user/:user_id",
					"by_agent":    "GET /api/v1/tickets/agent/:agent_id",
					"create":      "POST /api/v1/tickets",
					"update":      "PUT /api/v1/tickets/:id",
					"delete":      "DELETE /api/v1/tickets/:id",
					"assign":      "POST /api/v1/tickets/:id/assign",
					"close":       "POST /api/v1/tickets/:id/close",
					"reopen":      "POST /api/v1/tickets/:id/reopen",
					"messages":    "GET /api/v1/tickets/:ticket_id/messages",
					"send_message": "POST /api/v1/tickets/:ticket_id/messages",
				},
				"messages": gin.H{
					"list":        "GET /api/v1/messages",
					"get":         "GET /api/v1/messages/:id",
					"stats":       "GET /api/v1/messages/stats",
					"search":      "GET /api/v1/messages/search?q=query",
					"date_range":  "GET /api/v1/messages/date-range?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD",
					"by_user":     "GET /api/v1/messages/user/:user_id",
					"update":      "PUT /api/v1/messages/:id",
					"delete":      "DELETE /api/v1/messages/:id",
				},
			},
		})
	})
	
	return r
}
