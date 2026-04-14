# 專案架構說明

## 最終架構

```
template/
├── cmd/
│   └── api/
│       └── main.go                    ✅ 應用程式進入點
│
├── internal/
│   ├── config/
│   │   └── config.go                  ✅ 配置管理
│   │
│   ├── client/
│   │   └── postgrest.go               ✅ PostgREST HTTP 客戶端
│   │
│   ├── dto/
│   │   └── dto.go                     ✅ 所有資料傳輸對象
│   │
│   ├── handler/
│   │   └── user_handler.go            ✅ 用戶處理（包含認證）
│   │
│   ├── service/
│   │   └── user_service.go            ✅ 用戶業務邏輯（包含認證）
│   │
│   ├── repository/
│   │   └── user_repo.go               ✅ 用戶資料訪問
│   │
│   ├── middleware/
│   │   └── middleware.go              ✅ 所有中間件 (CORS, Auth, Admin)
│   │
│   └── utils/
│       └── utils.go                   ✅ 工具函數 (JWT, Password, Response)
│
├── database/
│   ├── migrations/                    ✅ SQL 遷移檔案
│   │   ├── 000001_init.up.sql
│   │   ├── 000001_init.down.sql
│   │   ├── 000002_create_users.up.sql
│   │   ├── 000002_create_users.down.sql
│   │   ├── 000003_rls_policies.up.sql
│   │   └── 000003_rls_policies.down.sql
│   │
│   └── connection.go                  ✅ PostgreSQL 連線 (可選)
│
├── router/
│   └── router.go                      ✅ 路由定義和依賴注入
│
├── .env.example                       ✅ 環境變數範例
├── .gitignore                         ✅ Git 忽略檔案
├── go.mod                             ✅ Go 模組定義
├── Makefile                           ✅ 常用指令
├── README.md                          ✅ 專案說明文檔
└── STRUCTURE.md                       ✅ 架構說明文檔 (本檔)
```

## 資料流向

```
HTTP Request
    ↓
Router (router/router.go)
    ↓
Middleware (authentication, CORS)
    ↓
Handler (internal/handler/)
    ↓
Service (internal/service/)
    ↓
Repository (internal/repository/)
    ↓
PostgREST Client (internal/client/)
    ↓
PostgREST (HTTP API)
    ↓
PostgreSQL Database
```

## 核心元件說明

### 1. cmd/api/main.go
- 應用程式進入點
- 載入配置
- 啟動 HTTP 伺服器

### 2. router/router.go
- 定義所有路由
- 初始化依賴注入
- 設定中間件

### 3. internal/handler/
- 處理 HTTP 請求和回應
- 驗證輸入資料
- 呼叫 Service 層

### 4. internal/service/
- 實作業務邏輯
- 協調多個 Repository
- 處理複雜運算

### 5. internal/repository/
- 資料訪問層
- 呼叫 PostgREST API
- 資料轉換

### 6. internal/client/postgrest.go
- 封裝 PostgREST HTTP 呼叫
- 提供 Get, Post, Patch, Delete 方法

### 7. internal/middleware/
- CORS 處理
- JWT 驗證
- 管理員權限檢查

### 8. internal/utils/
- JWT token 生成和驗證
- 密碼加密和驗證
- 統一的 Response 格式

### 9. internal/dto/
- API 輸入輸出資料結構
- 與 PostgREST 的資料轉換

### 10. database/migrations/
- SQL 遷移腳本
- Schema 定義
- RLS 策略

## 與 PostgREST 的整合

### 簡單 CRUD → PostgREST
```
Repository → PostgREST Client → PostgREST → PostgreSQL
```

### 複雜邏輯 → Go + PostgreSQL
```
Service → database/connection.go → PostgreSQL
```

## 新增功能的步驟

1. **建立 Migration**: `database/migrations/000004_xxx.up.sql`
2. **定義 DTO**: 在 `internal/dto/dto.go` 加入新的結構
3. **建立 Repository**: `internal/repository/xxx_repo.go`
4. **建立 Service**: `internal/service/xxx_service.go`
5. **建立 Handler**: `internal/handler/xxx_handler.go`
6. **註冊路由**: 在 `router/router.go` 加入路由

## 環境變數

所有配置都在 `internal/config/config.go` 管理，從環境變數讀取：

- `PORT`: API 伺服器端口
- `ENV`: 環境 (development/production)
- `DATABASE_URL`: PostgreSQL 連線字串
- `POSTGREST_URL`: PostgREST 服務地址
- `JWT_SECRET`: JWT 簽名密鑰
- `ALLOWED_ORIGINS`: CORS 允許的來源

## 安全性

1. **JWT 認證**: 所有需要認證的 API 都需要 Bearer token
2. **密碼加密**: 使用 bcrypt
3. **Row Level Security**: PostgreSQL RLS 保護資料
4. **CORS**: 限制允許的來源
5. **輸入驗證**: 使用 gin 的 binding 驗證

## 測試建議

每個層級都應該有對應的測試：

- `internal/handler/xxx_handler_test.go`
- `internal/service/xxx_service_test.go`
- `internal/repository/xxx_repo_test.go`

## 部署清單

✅ 設定生產環境變數
✅ 修改 JWT_SECRET
✅ 執行資料庫遷移
✅ 設定 CORS 允許的域名
✅ 建置 Docker 映像
✅ 設定 AWS RDS
✅ 部署到 ECS/EC2
✅ 設定 ALB
✅ 配置域名和 SSL

## 常用指令

```bash
# 開發
make dev

# 建置
make build

# 測試
make test

# 遷移
make migrate-up
make migrate-down

# 清理
make clean
```

## 依賴套件

- **gin**: HTTP 框架
- **jwt**: JWT 認證
- **bcrypt**: 密碼加密
- **pq**: PostgreSQL 驅動 (可選)

## 注意事項

1. ⚠️ 生產環境請務必修改 JWT_SECRET
2. ⚠️ 不要將 .env 檔案提交到 git
3. ⚠️ PostgREST 的 RLS 策略很重要，請仔細設定
4. ⚠️ 記得執行 `go mod tidy` 清理依賴
5. ⚠️ 部署前請執行完整測試

## 舊檔案清理

以下舊架構的檔案可以刪除（已不再使用）：

```
config/config.go                       # 已移到 internal/config/
database/common/                       # 不再需要 GORM models
database/database.go                   # 不再需要
database/migrate.go                    # 改用 golang-migrate
database/seed.go                       # 改用 SQL seeds
database/user/                         # 不再需要
internal/dto/user_dto.go              # 已整合到 dto.go
internal/handler/auth_handler.go       # 已整合到 user_handler.go
internal/middleware/api_middleware.go  # 已整合到 middleware.go
internal/repository/user/user_repo.go  # 已移到 repository/user_repo.go
internal/service/auth_service.go       # 已整合到 user_service.go
internal/utils/api_auth.go            # 已整合到 utils.go
internal/utils/api_utils.go           # 已整合到 utils.go
main.go                               # 已移到 cmd/api/main.go
router/api/                           # 已簡化到 router/router.go
```

可以執行以下指令清理：

```bash
# 刪除舊的檔案和目錄
rm -rf config/ database/common/ database/user/ router/api/ internal/repository/user/
rm main.go database/database.go database/migrate.go database/seed.go
rm internal/dto/user_dto.go internal/middleware/api_middleware.go
rm internal/utils/api_auth.go internal/utils/api_utils.go
```
