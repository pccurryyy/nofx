# Twitter Webhook 功能补丁文件

此文件记录了Twitter Webhook功能的源码修改，用于在官方项目更新后快速重新应用补丁。

**重要提示**：每次从开源项目更新后，需要按照此文件重新应用所有补丁。

---

## 📋 目录

1. [功能概述](#功能概述)
2. [修改文件总览](#修改文件总览)
3. [详细修改说明](#详细修改说明)
   - [文件1: api/server.go](#文件1-apiservergo)
   - [文件2: config/database.go](#文件2-configdatabasego)
4. [快速应用补丁脚本](#快速应用补丁脚本)
5. [验证方法](#验证方法)

---

## 功能概述

### 核心功能：Twitter Webhook 数据接收和存储

实现Twitter推文数据的webhook接收功能：
- ✅ 接收任意格式的webhook数据
- ✅ 自动保存原始数据到本地文件
- ✅ 解析并保存推文到MySQL数据库
- ✅ 支持分段数据接收
- ✅ 根据时间信息自动存储

---

## 修改文件总览

| 序号 | 文件路径 | 功能 | 修改行数 |
|------|---------|------|----------|
| 1 | `api/server.go` | 添加webhook路由和处理器 | ~10行 |
| 2 | `config/database.go` | 添加数据库表和方法 | ~30行 |
| **总计** | **2个文件** | **Twitter Webhook功能** | **~40行** |

---

## 详细修改说明

### 文件1: `api/server.go`

#### 修改位置 1: 导入部分

**原代码：**
```go
import (
	"nofx/auth"
	"nofx/config"
	"nofx/crypto"
	"nofx/decision"
	"nofx/hook"
	"nofx/manager"
	"nofx/trader"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)
```

**修改后：**
```go
import (
	"nofx/auth"
	"nofx/config"
	"nofx/crypto"
	"nofx/custom/twitter_webhook"  // 新增
	"nofx/decision"
	"nofx/hook"
	"nofx/manager"
	"nofx/trader"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)
```

**说明：** 添加Twitter webhook模块的导入

---

#### 修改位置 2: Server结构体

**原代码：**
```go
type Server struct {
	router        *gin.Engine
	httpServer    *http.Server
	traderManager *manager.TraderManager
	database      *config.Database
	cryptoHandler *CryptoHandler
	port          int
}
```

**修改后：**
```go
type Server struct {
	router            *gin.Engine
	httpServer        *http.Server
	traderManager     *manager.TraderManager
	database          *config.Database
	cryptoHandler     *CryptoHandler
	twitterWebhook    *twitter_webhook.Handler  // 新增
	port              int
}
```

**说明：** 添加Twitter webhook处理器字段

---

#### 修改位置 3: NewServer函数

**原代码：**
```go
	// 创建加密处理器
	cryptoHandler := NewCryptoHandler(cryptoService)

	s := &Server{
		router:        router,
		traderManager: traderManager,
		database:      database,
		cryptoHandler: cryptoHandler,
		port:          port,
	}

	// 设置路由
	s.setupRoutes()

	return s
```

**修改后：**
```go
	// 创建加密处理器
	cryptoHandler := NewCryptoHandler(cryptoService)

	// 创建Twitter webhook处理器  // 新增
	twitterWebhook := twitter_webhook.NewHandler(database)  // 新增

	s := &Server{
		router:         router,
		traderManager:  traderManager,
		database:       database,
		cryptoHandler:  cryptoHandler,
		twitterWebhook: twitterWebhook,  // 新增
		port:           port,
	}

	// 设置路由
	s.setupRoutes()

	// 启动缓冲区清理协程  // 新增
	go twitterWebhook.CleanupBuffers()  // 新增

	return s
```

**说明：** 创建Twitter webhook处理器并启动清理协程

---

#### 修改位置 4: setupRoutes函数

**原代码：**
```go
		// 认证相关路由（无需认证）
		api.POST("/register", s.handleRegister)
		api.POST("/login", s.handleLogin)
		api.POST("/verify-otp", s.handleVerifyOTP)
		api.POST("/complete-registration", s.handleCompleteRegistration)
```

**修改后：**
```go
		// 认证相关路由（无需认证）
		api.POST("/register", s.handleRegister)
		api.POST("/login", s.handleLogin)
		api.POST("/verify-otp", s.handleVerifyOTP)
		api.POST("/complete-registration", s.handleCompleteRegistration)

		// Twitter webhook（无需认证，用于接收外部平台数据）  // 新增
		api.POST("/webhook/twitter", s.twitterWebhook.HandleWebhook)  // 新增
```

**说明：** 添加Twitter webhook路由

---

#### 修改位置 5: Start函数（API文档日志）

**原代码：**
```go
	log.Printf("  • GET  /api/performance?trader_id=xxx - 指定trader的AI学习表现分析")
	log.Println()
```

**修改后：**
```go
	log.Printf("  • GET  /api/performance?trader_id=xxx - 指定trader的AI学习表现分析")
	log.Printf("  • POST /api/webhook/twitter  - Twitter数据webhook（无需认证，接收外部平台数据）")  // 新增
	log.Println()
```

**说明：** 在API文档中添加webhook端点说明

---

### 文件2: `config/database.go`

#### 修改位置 1: DatabaseInterface接口

**原代码：**
```go
	GetBetaCodeStats() (total, used int, err error)
	Close() error
}
```

**修改后：**
```go
	GetBetaCodeStats() (total, used int, err error)
	SaveTwitterTweet(tweetID, authorID, authorUsername, text string, createdAt time.Time, rawData string) error  // 新增
	Close() error
}
```

**说明：** 添加保存Twitter推文的方法接口

---

#### 修改位置 2: createTables函数 - 添加twitter_tweets表

**原代码：**
```go
		// 内测码表
		`CREATE TABLE IF NOT EXISTS beta_codes (
			code VARCHAR(191) PRIMARY KEY,
			used TINYINT(1) DEFAULT 0,
			used_by VARCHAR(191) DEFAULT '',
			used_at DATETIME DEFAULT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}
```

**修改后：**
```go
		// 内测码表
		`CREATE TABLE IF NOT EXISTS beta_codes (
			code VARCHAR(191) PRIMARY KEY,
			used TINYINT(1) DEFAULT 0,
			used_by VARCHAR(191) DEFAULT '',
			used_at DATETIME DEFAULT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		// Twitter推文表  // 新增
		`CREATE TABLE IF NOT EXISTS twitter_tweets (  // 新增
			id BIGINT PRIMARY KEY AUTO_INCREMENT,  // 新增
			tweet_id VARCHAR(191) UNIQUE,  // 新增
			author_id VARCHAR(191),  // 新增
			author_username VARCHAR(255),  // 新增
			text TEXT,  // 新增
			created_at DATETIME NOT NULL,  // 新增
			received_at DATETIME DEFAULT CURRENT_TIMESTAMP,  // 新增
			raw_data JSON,  // 新增
			INDEX idx_created_at (created_at),  // 新增
			INDEX idx_received_at (received_at),  // 新增
			INDEX idx_author_id (author_id)  // 新增
		)`,  // 新增
	}
```

**说明：** 添加Twitter推文表结构

---

#### 修改位置 3: 添加SaveTwitterTweet方法

**在 `GetBetaCodeStats()` 方法之后添加：**

**新增代码：**
```go
// SaveTwitterTweet 保存Twitter推文到数据库
func (d *Database) SaveTwitterTweet(tweetID, authorID, authorUsername, text string, createdAt time.Time, rawData string) error {
	query := `
		INSERT INTO twitter_tweets (tweet_id, author_id, author_username, text, created_at, raw_data)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			author_id = VALUES(author_id),
			author_username = VALUES(author_username),
			text = VALUES(text),
			created_at = VALUES(created_at),
			raw_data = VALUES(raw_data),
			received_at = CURRENT_TIMESTAMP
	`

	_, err := d.db.Exec(query, tweetID, authorID, authorUsername, text, createdAt, rawData)
	if err != nil {
		return fmt.Errorf("保存推文失败: %w", err)
	}

	return nil
}
```

**说明：** 实现保存Twitter推文到数据库的方法

---

## 快速应用补丁脚本

### 应用步骤

1. **确保custom目录存在**
   ```bash
   # custom/twitter_webhook/twitter_webhook.go 应该已经存在
   ```

2. **修改 `api/server.go`**
   - 在导入部分添加：`"nofx/custom/twitter_webhook"`
   - 在Server结构体中添加：`twitterWebhook *twitter_webhook.Handler`
   - 在NewServer函数中创建处理器并启动清理协程
   - 在setupRoutes中添加路由：`api.POST("/webhook/twitter", s.twitterWebhook.HandleWebhook)`
   - 在Start函数的API文档中添加webhook说明

3. **修改 `config/database.go`**
   - 在DatabaseInterface接口中添加：`SaveTwitterTweet(...) error`
   - 在createTables函数的queries数组中添加twitter_tweets表定义
   - 在文件末尾添加SaveTwitterTweet方法实现

---

## 验证方法

### 1. 编译验证

```bash
go build
```

应该能成功编译，没有错误。

### 2. 功能验证

1. **启动程序**
   ```bash
   ./nofx
   ```

2. **查看日志**
   应该看到：
   ```
   ✅ 数据库连接成功 (MySQL)
   📊 API文档:
     • POST /api/webhook/twitter  - Twitter数据webhook（无需认证，接收外部平台数据）
   ```

3. **测试webhook**
   ```bash
   curl -X POST http://localhost:8080/api/webhook/twitter \
     -H "Content-Type: application/json" \
     -d '{"push_type":"new_tweet","tweet":{"tweet_id":"test123","text":"测试推文","publish_time":1733654400},"user":{"screen_name":"testuser"}}'
   ```

4. **验证数据保存**
   - 检查 `webhook_data/` 目录是否有新文件
   - 检查数据库 `twitter_tweets` 表是否有新记录

### 3. 数据库表验证

在 MySQL 中执行：

```sql
USE nofx;

-- 检查表是否存在
SHOW TABLES LIKE 'twitter_tweets';

-- 查看表结构
DESC twitter_tweets;

-- 查看数据
SELECT * FROM twitter_tweets ORDER BY received_at DESC LIMIT 10;
```

---

## 数据格式说明

### 接收的数据格式

```json
{
  "push_type": "new_tweet",
  "title": "用户 发布新推文",
  "content": "推文内容预览",
  "user": {
    "id": 123,
    "id_str": "123456",
    "name": "用户名",
    "screen_name": "用户昵称"
  },
  "tweet": {
    "tweet_id": "1997949104442478603",
    "user_id": "551398101",
    "text": "推文完整内容",
    "publish_time": 1765183161,
    "created_at": 1765183295,
    "media_type": "photo",
    "medias": ["https://..."]
  }
}
```

### 存储位置

- **本地文件**: `webhook_data/时间戳_IP.json` + `.meta.json`
- **数据库表**: `twitter_tweets`

---

## 注意事项

1. **数据目录**: 确保程序有权限创建 `webhook_data` 目录
2. **数据库连接**: 确保MySQL数据库正常运行
3. **webhook地址**: 使用内网穿透（如ngrok）时，地址会变化
4. **数据清理**: 定期清理 `webhook_data` 目录中的旧文件（可选）

---

## 修改统计

| 功能 | 修改文件数 | 新增代码行数 | 说明 |
|------|-----------|-------------|------|
| Webhook路由 | 1 | ~10 | api/server.go |
| 数据库支持 | 1 | ~30 | config/database.go |
| **总计** | **2** | **~40** | **Twitter Webhook功能** |

---

## 更新历史

- **2025-12-08**: 初始版本，完成Twitter Webhook功能补丁文档

---

## 相关文档

- [Twitter Webhook模块说明](./twitter_webhook/README.md)
- [数据库迁移补丁](./数据库迁移补丁.md)

---

**最后更新**: 2025-12-08  
**维护者**: NOFX 开发团队












