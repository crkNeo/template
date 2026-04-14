# 架構變更記錄

## 整合 Auth 到 User

所有認證相關的功能現在都整合到 User 模組中，不再有獨立的 Auth 層。

### 變更內容

#### 刪除的檔案
- ✅ `internal/handler/auth_handler.go` - 已刪除
- ✅ `internal/service/auth_service.go` - 已刪除

#### 修改的檔案

**1. internal/service/user_service.go**
- 加入 `jwtSecret` 欄位
- 建構函數新增 `jwtSecret` 參數
- 新增 `Login()` 方法
- 新增 `Register()` 方法

**2. internal/handler/user_handler.go**
- 移除 `authService` 依賴
- 建構函數改為只接收 `userService`
- Login 和 Register 方法改為呼叫 `userService`

**3. router/router.go**
- 移除 `authService` 初始化
- `userService` 建構時傳入 `jwtSecret`
- `userHandler` 建構時只傳入 `userService`

### 架構優勢

1. **更簡潔** - 減少了一個 service 層，程式碼更集中
2. **更符合邏輯** - Login/Register 本質上就是用戶操作
3. **更易維護** - 所有用戶相關邏輯都在同一個模組
4. **更少依賴** - Handler 只依賴一個 service

### 最終架構

```
User Module
├── Handler (user_handler.go)
│   ├── Login()           → UserService.Login()
│   ├── Register()        → UserService.Register()
│   ├── GetUser()         → UserService.GetUser()
│   ├── GetUsers()        → UserService.GetUsers()
│   ├── GetMe()           → UserService.GetUser()
│   ├── UpdateUser()      → UserService.UpdateUser()
│   ├── ChangePassword()  → UserService.ChangePassword()
│   └── DeleteUser()      → UserService.DeleteUser()
│
├── Service (user_service.go)
│   ├── Login()           # 認證 + 生成 JWT
│   ├── Register()        # 註冊 + 生成 JWT
│   ├── GetUser()
│   ├── GetUsers()
│   ├── UpdateUser()
│   ├── ChangePassword()
│   └── DeleteUser()
│
└── Repository (user_repo.go)
    ├── FindByID()
    ├── FindByUsername()
    ├── FindByEmail()
    ├── FindAll()
    ├── Create()
    ├── Update()
    └── Delete()
```

### API 路由

所有端點都在 `/api/users` 下：

```
公開端點（不需認證）:
├── POST /api/users/login
└── POST /api/users/register

需認證端點:
├── GET    /api/users/me
├── GET    /api/users
├── GET    /api/users/:id
├── PUT    /api/users/:id
├── PUT    /api/users/:id/password
└── DELETE /api/users/:id
```

### 核心檔案清單

專案現在只包含這些核心檔案：

```
template/
├── cmd/api/main.go
├── internal/
│   ├── client/postgrest.go
│   ├── config/config.go
│   ├── dto/dto.go
│   ├── handler/user_handler.go          # 整合了 auth
│   ├── middleware/middleware.go
│   ├── repository/user_repo.go
│   ├── service/user_service.go          # 整合了 auth
│   └── utils/utils.go
├── database/
│   ├── connection.go
│   └── migrations/
├── router/router.go
└── 配置檔案 (.env.example, go.mod, Makefile 等)
```

### 升級指南

如果你有其他模組要遵循這個模式：

1. **不要建立獨立的 Auth Service**
2. **將 Login/Register 放在相應的業務模組**
3. **Service 需要 JWT 功能時傳入 jwtSecret**
4. **保持路由結構統一** - 所有功能都在主要資源路徑下

### 範例：新增 Post 模組

```go
// internal/service/post_service.go
type PostService struct {
    postRepo  *repository.PostRepository
    jwtSecret string  // 如果需要生成 token
}

// 不需要 PostAuthService！
// 如果 Post 模組需要特殊認證邏輯，直接加在 PostService
```

---

**日期**: 2024-12-22
**狀態**: ✅ 完成
