# Go Template with PostgreSQL + PostgREST

一個精簡的 Go API 模板專案，整合 PostgreSQL 和 PostgREST，採用分層架構設計。

## 架構特色

- **PostgreSQL** - 主要資料庫
- **PostgREST** - 自動生成 RESTful API 處理簡單 CRUD
- **Go API** - 處理認證和複雜業務邏輯
- **分層架構** - Handler → Service → Repository
- **JWT 認證** - 使用 JWT token 進行身份驗證
- **Row Level Security** - PostgreSQL RLS 保護資料安全

## 專案結構

```
template/
├── cmd/
│   └── api/
│       └── main.go              # 應用程式進入點
│
├── internal/
│   ├── config/                  # 配置管理
│   ├── handler/                 # HTTP 處理層
│   ├── service/                 # 業務邏輯層
│   ├── repository/              # 資料訪問層
│   ├── dto/                     # 資料傳輸對象
│   ├── middleware/              # 中間件
│   ├── client/                  # PostgREST 客戶端
│   └── utils/                   # 工具函數
│
├── database/
│   ├── migrations/              # SQL 遷移檔案
│   └── connection.go            # 資料庫連線
│
├── router/
│   └── router.go                # 路由定義
│
├── .env.example                 # 環境變數範例
├── go.mod
├── Makefile
└── README.md
```

## 快速開始

### 1. 環境需求

- Go 1.21+
- PostgreSQL 15+
- PostgREST (可選，用於簡單 CRUD)
- [golang-migrate](https://github.com/golang-migrate/migrate) (用於資料庫遷移)

### 2. 安裝依賴

```bash
# 安裝 Go 依賴
go mod download

# 安裝 golang-migrate
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### 3. 設定環境變數

```bash
# 複製環境變數範例
cp .env.example .env

# 編輯 .env 檔案，設定你的資料庫連線等資訊
```

### 4. 啟動資料庫

使用 Docker Compose 快速啟動 PostgreSQL 和 PostgREST：

```bash
# 建立 docker-compose.yml
cat > docker-compose.yml << 'EOF'
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: myapp
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: secret
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  postgrest:
    image: postgrest/postgrest:latest
    environment:
      PGRST_DB_URI: postgres://postgres:secret@postgres:5432/myapp
      PGRST_DB_SCHEMA: api
      PGRST_DB_ANON_ROLE: anonymous
      PGRST_JWT_SECRET: your-secret-key-min-32-characters-long-please-change-me
    ports:
      - "3000:3000"
    depends_on:
      - postgres

volumes:
  postgres_data:
EOF

# 啟動服務
docker-compose up -d
```

### 5. 執行資料庫遷移

```bash
# 設定環境變數
export DATABASE_URL="postgres://postgres:secret@localhost:5432/myapp?sslmode=disable"

# 執行遷移
make migrate-up
```

### 6. 啟動 Go API

```bash
# 開發模式
make dev

# 或直接執行
go run cmd/api/main.go
```

伺服器將在 `http://localhost:8080` 啟動

## API 端點

所有 API 都在 `/api/users` 路徑下。

### 公開端點（不需認證）

#### 註冊新用戶
```bash
POST /api/users/register
Content-Type: application/json

{
  "username": "john",
  "email": "john@example.com",
  "password": "password123"
}
```

**回應：**
```json
{
  "status": "ok",
  "code": 0,
  "message": "",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "john",
      "email": "john@example.com",
      "role": "user"
    }
  }
}
```

#### 登入
```bash
POST /api/users/login
Content-Type: application/json

{
  "username": "john",
  "password": "password123"
}
```

### 需要認證的端點

所有以下 API 都需要在 Header 中帶入 JWT token：
```
Authorization: Bearer <your-token>
```

#### 取得當前用戶資訊
```bash
GET /api/users/me
```

#### 取得所有用戶
```bash
GET /api/users?limit=10&offset=0
```

#### 取得特定用戶
```bash
GET /api/users/:id
```

#### 更新用戶資訊
```bash
PUT /api/users/:id
Content-Type: application/json

{
  "email": "newemail@example.com"
}
```

#### 修改密碼
```bash
PUT /api/users/:id/password
Content-Type: application/json

{
  "old_password": "password123",
  "new_password": "newpassword456"
}
```

#### 刪除用戶
```bash
DELETE /api/users/:id
```

### 健康檢查

```bash
GET /health
```

## 資料庫遷移

### 建立新的遷移

```bash
migrate create -ext sql -dir database/migrations -seq create_posts_table
```

這會建立兩個檔案：
- `000004_create_posts_table.up.sql` - 升級腳本
- `000004_create_posts_table.down.sql` - 降級腳本

### 執行遷移

```bash
# 升級到最新版本
make migrate-up

# 回退一個版本
make migrate-down
```

## PostgREST 使用

PostgREST 會自動將 `api` schema 的表格轉換成 RESTful API。

### 直接呼叫 PostgREST (不經過 Go API)

```bash
# 取得所有用戶
GET http://localhost:3000/users

# 篩選查詢
GET http://localhost:3000/users?username=eq.john

# 分頁
GET http://localhost:3000/users?limit=10&offset=0

# 排序
GET http://localhost:3000/users?order=created_at.desc
```

更多 PostgREST 查詢語法請參考 [PostgREST 文檔](https://postgrest.org/en/stable/api.html)

## 開發指南

### 新增功能模組

以新增 Posts 功能為例：

#### 1. 建立資料庫遷移

```sql
-- database/migrations/000004_create_posts.up.sql
CREATE TABLE api.posts (
    id SERIAL PRIMARY KEY,
    user_id INT REFERENCES api.users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TRIGGER set_updated_at
    BEFORE UPDATE ON api.posts
    FOR EACH ROW
    EXECUTE FUNCTION api.trigger_set_timestamp();
```

#### 2. 定義 DTO

```go
// internal/dto/dto.go
type Post struct {
    ID        uint      `json:"id"`
    UserID    uint      `json:"user_id"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

#### 3. 建立 Repository

```go
// internal/repository/post_repo.go
type PostRepository struct {
    postgrest *client.PostgRESTClient
}

func (r *PostRepository) FindByUserID(userID uint) ([]dto.Post, error) {
    // 實作邏輯
}
```

#### 4. 建立 Service

```go
// internal/service/post_service.go
type PostService struct {
    postRepo *repository.PostRepository
}

func (s *PostService) GetUserPosts(userID uint) ([]dto.Post, error) {
    // 實作邏輯
}
```

#### 5. 建立 Handler

```go
// internal/handler/post_handler.go
type PostHandler struct {
    postService *service.PostService
}

func (h *PostHandler) GetUserPosts(c *gin.Context) {
    // 實作邏輯
}
```

#### 6. 註冊路由

```go
// router/router.go
posts := protected.Group("/posts")
{
    posts.GET("", postHandler.GetUserPosts)
    posts.POST("", postHandler.CreatePost)
}
```

## 測試

```bash
# 執行所有測試
make test

# 執行特定套件測試
go test -v ./internal/service/...
```

## 部署

### 建置

```bash
# 編譯二進位檔案
make build

# 執行
./bin/api
```

### Docker

```bash
# 建立 Dockerfile
cat > Dockerfile << 'EOF'
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o bin/api cmd/api/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/api .
EXPOSE 8080
CMD ["./api"]
EOF

# 建置映像
docker build -t myapp-api .

# 執行
docker run -p 8080:8080 --env-file .env myapp-api
```

### AWS 部署建議

1. **資料庫**: 使用 RDS PostgreSQL
2. **API**: 部署到 ECS/Fargate 或 EC2
3. **PostgREST**: 同樣部署到 ECS (內部使用)
4. **負載均衡**: 使用 ALB
5. **環境變數**: 使用 AWS Secrets Manager 或 Parameter Store

## 常見問題

### Q: 何時該用 Go API，何時該用 PostgREST？

- **Go API**: 認證、複雜業務邏輯、需要整合第三方服務
- **PostgREST**: 簡單 CRUD、資料查詢、報表

### Q: 如何保護 PostgREST 的安全？

使用 PostgreSQL Row Level Security (RLS)，已在 `000003_rls_policies.up.sql` 中設定。

### Q: 密碼如何加密？

使用 bcrypt 加密，在 `internal/utils/utils.go` 中的 `HashPassword` 函數。

### Q: JWT Secret 如何設定？

在生產環境中，請使用強隨機字串（至少 32 字元），並透過環境變數設定。

## 授權

MIT License

## 貢獻

歡迎提交 Issue 和 Pull Request！
