# سیستم مدیریت کاربران، مقالات، تیکت‌ها و پیام‌ها

این پروژه یک سیستم کامل مدیریت کاربران، مقالات/اخبار، سیستم تیکتینگ/پشتیبانی و پیام‌های داخل تیکت‌ها با سه نوع نقش مختلف است:

## نقش‌های کاربری

- **Customer (کاربر عمومی)**: کاربران عادی سیستم
- **Agent (کارشناس)**: کارشناسان و پشتیبانان
- **Admin (ادمین)**: مدیران سیستم

## ساختار پایگاه داده

### جدول Users

| فیلد | نوع | توضیحات |
|------|-----|---------|
| id | uint | کلید اصلی (Primary Key) |
| name | string | نام کاربر |
| email | string | ایمیل (منحصر به فرد) |
| phone | string | شماره تلفن (منحصر به فرد) |
| password_hash | string | رمز عبور هش شده |
| role | string | نقش کاربر (customer/agent/admin) |
| created_at | time.Time | زمان ایجاد |
| updated_at | time.Time | زمان آخرین به‌روزرسانی |
| deleted_at | time.Time | زمان حذف (Soft Delete) |

### جدول Articles

| فیلد | نوع | توضیحات |
|------|-----|---------|
| id | uint | کلید اصلی (Primary Key) |
| title | string | عنوان مقاله |
| content | text | محتوای مقاله |
| image_url | string | آدرس تصویر |
| author_id | uint | شناسه نویسنده (Foreign Key → users.id) |
| created_at | time.Time | زمان ایجاد |
| updated_at | time.Time | زمان آخرین به‌روزرسانی |
| deleted_at | time.Time | زمان حذف (Soft Delete) |

### جدول Tickets

| فیلد | نوع | توضیحات |
|------|-----|---------|
| id | uint | کلید اصلی (Primary Key) |
| user_id | uint | شناسه کاربر (Foreign Key → users.id) |
| agent_id | uint | شناسه کارشناس (Foreign Key → users.id, nullable) |
| subject | string | موضوع تیکت |
| description | text | توضیحات تیکت |
| status | string | وضعیت (open/in_progress/closed) |
| created_at | time.Time | زمان ایجاد |
| updated_at | time.Time | زمان آخرین به‌روزرسانی |
| deleted_at | time.Time | زمان حذف (Soft Delete) |

### جدول Ticket Messages

| فیلد | نوع | توضیحات |
|------|-----|---------|
| id | uint | کلید اصلی (Primary Key) |
| ticket_id | uint | شناسه تیکت (Foreign Key → tickets.id) |
| sender_id | uint | شناسه فرستنده (Foreign Key → users.id) |
| message | text | متن پیام |
| attachment_url | string | آدرس فایل پیوست (nullable) |
| created_at | time.Time | زمان ایجاد |
| updated_at | time.Time | زمان آخرین به‌روزرسانی |
| deleted_at | time.Time | زمان حذف (Soft Delete) |

## API Endpoints

### کاربران

- `POST /api/v1/users/register` - ثبت‌نام کاربر جدید
- `POST /api/v1/users/login` - ورود کاربر
- `GET /api/v1/users` - دریافت تمام کاربران
- `GET /api/v1/users/:id` - دریافت کاربر بر اساس ID
- `GET /api/v1/users/role/:role` - دریافت کاربران بر اساس نقش
- `PUT /api/v1/users/:id` - به‌روزرسانی اطلاعات کاربر
- `DELETE /api/v1/users/:id` - حذف کاربر
- `PUT /api/v1/users/:id/password` - تغییر رمز عبور

### مقالات

- `GET /api/v1/articles` - دریافت تمام مقالات (با pagination)
- `GET /api/v1/articles/:id` - دریافت مقاله بر اساس ID
- `GET /api/v1/articles/search?q=query` - جستجو در مقالات
- `GET /api/v1/articles/recent` - دریافت آخرین مقالات
- `GET /api/v1/articles/stats` - دریافت آمار مقالات
- `GET /api/v1/articles/author/:author_id` - دریافت مقالات نویسنده
- `POST /api/v1/articles` - ایجاد مقاله جدید (نیاز به احراز هویت)
- `PUT /api/v1/articles/:id` - به‌روزرسانی مقاله (نیاز به احراز هویت)
- `DELETE /api/v1/articles/:id` - حذف مقاله (نیاز به احراز هویت)

### تیکت‌ها

- `GET /api/v1/tickets` - دریافت تمام تیکت‌ها (با pagination)
- `GET /api/v1/tickets/:id` - دریافت تیکت بر اساس ID
- `GET /api/v1/tickets/stats` - دریافت آمار تیکت‌ها
- `GET /api/v1/tickets/recent` - دریافت آخرین تیکت‌ها
- `GET /api/v1/tickets/unassigned` - دریافت تیکت‌های تخصیص نیافته
- `GET /api/v1/tickets/status/:status` - دریافت تیکت‌ها بر اساس وضعیت
- `GET /api/v1/tickets/user/:user_id` - دریافت تیکت‌های کاربر
- `GET /api/v1/tickets/agent/:agent_id` - دریافت تیکت‌های کارشناس
- `POST /api/v1/tickets` - ایجاد تیکت جدید (نیاز به احراز هویت)
- `PUT /api/v1/tickets/:id` - به‌روزرسانی تیکت (نیاز به احراز هویت)
- `DELETE /api/v1/tickets/:id` - حذف تیکت (نیاز به احراز هویت)
- `POST /api/v1/tickets/:id/assign` - تخصیص تیکت به کارشناس
- `POST /api/v1/tickets/:id/close` - بستن تیکت
- `POST /api/v1/tickets/:id/reopen` - بازگشایی تیکت
- `GET /api/v1/tickets/:ticket_id/messages` - دریافت پیام‌های تیکت
- `POST /api/v1/tickets/:ticket_id/messages` - ارسال پیام در تیکت

### پیام‌های تیکت

- `GET /api/v1/messages` - دریافت آخرین پیام‌ها
- `GET /api/v1/messages/:id` - دریافت پیام بر اساس ID
- `GET /api/v1/messages/stats` - دریافت آمار پیام‌ها
- `GET /api/v1/messages/search?q=query` - جستجو در پیام‌ها
- `GET /api/v1/messages/date-range?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD` - دریافت پیام‌ها در بازه زمانی
- `GET /api/v1/messages/user/:user_id` - دریافت پیام‌های کاربر
- `PUT /api/v1/messages/:id` - به‌روزرسانی پیام (نیاز به احراز هویت)
- `DELETE /api/v1/messages/:id` - حذف پیام (نیاز به احراز هویت)

## نصب و راه‌اندازی

1. نصب dependencies:
```bash
go mod tidy
```

2. اجرای پروژه:
```bash
go run main.go
```

سرور روی پورت 8080 راه‌اندازی می‌شود.

## مثال استفاده

### ثبت‌نام کاربر جدید
```bash
curl -X POST http://localhost:8080/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "علی احمدی",
    "email": "ali@example.com",
    "phone": "09123456789",
    "password": "123456",
    "role": "customer"
  }'
```

### ورود کاربر
```bash
curl -X POST http://localhost:8080/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "ali@example.com",
    "password": "123456"
  }'
```

### دریافت تمام کاربران
```bash
curl -X GET http://localhost:8080/api/v1/users
```

### ایجاد مقاله جدید
```bash
curl -X POST http://localhost:8080/api/v1/articles \
  -H "Content-Type: application/json" \
  -H "User-ID: 1" \
  -d '{
    "title": "عنوان مقاله",
    "content": "محتوای مقاله...",
    "image_url": "https://example.com/image.jpg",
    "author_id": 1
  }'
```

### دریافت تمام مقالات
```bash
curl -X GET "http://localhost:8080/api/v1/articles?page=1&limit=10"
```

### جستجو در مقالات
```bash
curl -X GET "http://localhost:8080/api/v1/articles/search?q=کلمه%20کلیدی"
```

### دریافت مقالات نویسنده
```bash
curl -X GET "http://localhost:8080/api/v1/articles/author/1?page=1&limit=10"
```

### ایجاد تیکت جدید
```bash
curl -X POST http://localhost:8080/api/v1/tickets \
  -H "Content-Type: application/json" \
  -d '{
    "subject": "مشکل در ورود به سیستم",
    "description": "نمی‌توانم با رمز عبور وارد شوم",
    "user_id": 1
  }'
```

### دریافت تمام تیکت‌ها
```bash
curl -X GET "http://localhost:8080/api/v1/tickets?page=1&limit=10"
```

### تخصیص تیکت به کارشناس
```bash
curl -X POST http://localhost:8080/api/v1/tickets/1/assign \
  -H "Content-Type: application/json" \
  -H "User-ID: 2" \
  -d '{
    "agent_id": 2
  }'
```

### بستن تیکت
```bash
curl -X POST http://localhost:8080/api/v1/tickets/1/close \
  -H "User-ID: 2"
```

### دریافت تیکت‌های تخصیص نیافته
```bash
curl -X GET "http://localhost:8080/api/v1/tickets/unassigned"
```

### ارسال پیام در تیکت
```bash
curl -X POST http://localhost:8080/api/v1/tickets/1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "ticket_id": 1,
    "sender_id": 1,
    "message": "مشکل حل شد، ممنون از پشتیبانی",
    "attachment_url": "https://example.com/screenshot.jpg"
  }'
```

### دریافت پیام‌های تیکت
```bash
curl -X GET "http://localhost:8080/api/v1/tickets/1/messages?page=1&limit=20" \
  -H "User-ID: 1"
```

### جستجو در پیام‌ها
```bash
curl -X GET "http://localhost:8080/api/v1/messages/search?q=مشکل"
```

### دریافت پیام‌ها در بازه زمانی
```bash
curl -X GET "http://localhost:8080/api/v1/messages/date-range?start_date=2024-01-01&end_date=2024-01-31"
```

## ویژگی‌های امنیتی

- رمز عبور با bcrypt هش می‌شود
- JWT token برای احراز هویت
- Soft Delete برای حفاظت از داده‌ها
- اعتبارسنجی ورودی‌ها
- بررسی منحصر به فرد بودن ایمیل و شماره تلفن
- کنترل دسترسی برای ایجاد/ویرایش/حذف مقالات
- فقط کارشناسان و ادمین‌ها می‌توانند مقاله ایجاد کنند
- فقط نویسنده مقاله یا ادمین می‌تواند آن را ویرایش/حذف کند
- کنترل دسترسی برای مدیریت تیکت‌ها
- فقط صاحب تیکت، کارشناس تخصیص یافته یا ادمین می‌تواند تیکت را ویرایش کند
- فقط کارشناسان و ادمین‌ها می‌توانند تیکت تخصیص دهند
- فقط کارشناس تخصیص یافته یا ادمین می‌تواند تیکت را ببندد
- کنترل دسترسی برای پیام‌های تیکت
- فقط صاحب تیکت، کارشناس تخصیص یافته یا ادمین می‌تواند پیام ارسال کند
- فقط فرستنده پیام یا ادمین می‌تواند پیام را ویرایش/حذف کند
- فقط پیام‌های جدید (کمتر از 5 دقیقه) قابل ویرایش هستند

## تکنولوژی‌های استفاده شده

- **Go 1.25**
- **Gin** - فریمورک وب
- **GORM** - ORM برای پایگاه داده
- **SQLite** - پایگاه داده
- **JWT** - احراز هویت
- **bcrypt** - هش کردن رمز عبور
