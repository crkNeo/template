# API 文檔

## Base URL

```
http://localhost:8080/api
```

## 認證

所有需要認證的端點都需要在 Header 中帶入 JWT token：

```
Authorization: Bearer <your-token>
```

---

## 用戶 API

所有用戶相關的 API 都在 `/api/users` 路徑下。

### 公開端點（不需認證）

#### 1. 用戶註冊

**端點**: `POST /api/users/register`

**請求範例**:
```json
{
  "username": "john",
  "email": "john@example.com",
  "password": "password123"
}
```

**成功回應** (200):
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

#### 2. 用戶登入

**端點**: `POST /api/users/login`

**請求範例**:
```json
{
  "username": "john",
  "password": "password123"
}
```

**成功回應** (200):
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

---

### 需要認證的端點

#### 3. 取得當前用戶資訊

**端點**: `GET /api/users/me`

**Headers**:
```
Authorization: Bearer <token>
```

**成功回應** (200):
```json
{
  "status": "ok",
  "code": 0,
  "message": "",
  "data": {
    "id": 1,
    "username": "john",
    "email": "john@example.com",
    "role": "user",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### 4. 取得所有用戶（分頁）

**端點**: `GET /api/users?limit=10&offset=0`

**Query Parameters**:
- `limit` (可選): 每頁數量，預設 10，最大 100
- `offset` (可選): 起始位置，預設 0

**Headers**:
```
Authorization: Bearer <token>
```

**成功回應** (200):
```json
{
  "status": "ok",
  "code": 0,
  "message": "",
  "data": [
    {
      "id": 1,
      "username": "john",
      "email": "john@example.com",
      "role": "user",
      "created_at": "2024-01-01T00:00:00Z",
      "updated_at": "2024-01-01T00:00:00Z"
    },
    {
      "id": 2,
      "username": "jane",
      "email": "jane@example.com",
      "role": "user",
      "created_at": "2024-01-02T00:00:00Z",
      "updated_at": "2024-01-02T00:00:00Z"
    }
  ]
}
```

#### 5. 取得特定用戶

**端點**: `GET /api/users/:id`

**Headers**:
```
Authorization: Bearer <token>
```

**成功回應** (200):
```json
{
  "status": "ok",
  "code": 0,
  "message": "",
  "data": {
    "id": 1,
    "username": "john",
    "email": "john@example.com",
    "role": "user",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

#### 6. 更新用戶資訊

**端點**: `PUT /api/users/:id`

**注意**: 只能更新自己的資訊

**Headers**:
```
Authorization: Bearer <token>
```

**請求範例**:
```json
{
  "email": "newemail@example.com"
}
```

**成功回應** (200):
```json
{
  "status": "ok",
  "code": 0,
  "message": "",
  "data": {
    "id": 1,
    "username": "john",
    "email": "newemail@example.com",
    "role": "user",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T12:00:00Z"
  }
}
```

#### 7. 修改密碼

**端點**: `PUT /api/users/:id/password`

**注意**: 只能修改自己的密碼

**Headers**:
```
Authorization: Bearer <token>
```

**請求範例**:
```json
{
  "old_password": "password123",
  "new_password": "newpassword456"
}
```

**成功回應** (200):
```json
{
  "status": "ok",
  "code": 0,
  "message": "",
  "data": {
    "message": "Password changed successfully"
  }
}
```

#### 8. 刪除用戶

**端點**: `DELETE /api/users/:id`

**注意**: 只能刪除自己的帳號

**Headers**:
```
Authorization: Bearer <token>
```

**成功回應** (200):
```json
{
  "status": "ok",
  "code": 0,
  "message": "",
  "data": {
    "message": "User deleted successfully"
  }
}
```

---

## 錯誤回應格式

所有錯誤都使用統一格式：

```json
{
  "status": "error",
  "code": -1,
  "message": "錯誤訊息",
  "data": null
}
```

### 常見錯誤碼

- `0`: 成功
- `-1`: 一般錯誤（認證失敗、權限不足等）
- `1`: 輸入無效

### 常見錯誤訊息

- `"Authorization header is required"` - 缺少認證 Header
- `"Invalid token format"` - Token 格式錯誤
- `"Invalid or expired token"` - Token 無效或過期
- `"User ID does not match"` - 嘗試操作其他用戶的資料
- `"invalid username or password"` - 登入失敗
- `"username already exists"` - 註冊時用戶名已存在
- `"email already exists"` - 註冊時 Email 已存在
- `"user not found"` - 用戶不存在
- `"Input is invalid"` - 請求資料格式錯誤

---

## 健康檢查

**端點**: `GET /health`

**成功回應** (200):
```json
{
  "status": "ok",
  "env": "development"
}
```

---

## 使用範例

### cURL

#### 註冊
```bash
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john",
    "email": "john@example.com",
    "password": "password123"
  }'
```

#### 登入
```bash
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john",
    "password": "password123"
  }'
```

#### 取得當前用戶（需要先登入取得 token）
```bash
curl -X GET http://localhost:8080/api/users/me \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

#### 更新用戶資訊
```bash
curl -X PUT http://localhost:8080/api/users/1 \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "email": "newemail@example.com"
  }'
```

### JavaScript (fetch)

#### 註冊
```javascript
const response = await fetch('http://localhost:8080/api/users/register', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    username: 'john',
    email: 'john@example.com',
    password: 'password123'
  })
});

const data = await response.json();
console.log(data);
```

#### 使用 Token 取得用戶資訊
```javascript
const token = 'YOUR_TOKEN_HERE';

const response = await fetch('http://localhost:8080/api/users/me', {
  method: 'GET',
  headers: {
    'Authorization': `Bearer ${token}`
  }
});

const data = await response.json();
console.log(data);
```

---

## 注意事項

1. **Token 有效期**: JWT token 有效期為 24 小時
2. **密碼要求**: 最少 6 個字元
3. **用戶名要求**: 3-64 個字元
4. **Email 驗證**: 必須是有效的 Email 格式
5. **權限控制**: 用戶只能修改/刪除自己的資料（除非是 admin）
6. **CORS**: 預設允許所有來源，生產環境請在 `.env` 中設定 `ALLOWED_ORIGINS`
