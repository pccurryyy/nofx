# Twitter Webhook 功能说明文档

## 核心流程

1. 📥 **接收**：通过 Webhook 接收推文数据
2. 💾 **存储**：保存到本地文件和数据库
3. 🤖 **应用**：在 AI 决策时获取并混合到 prompt 中

---

## 第一部分：如何获取推特信息

### 1.1 Webhook 接收机制

#### 1.1.1 Webhook 端点

**端点地址：**
```
POST /api/webhook/twitter
```

#### 1.1.2 接收流程

```mermaid
graph LR
    A[外部平台] -->|POST请求| B[Webhook端点]
    B --> C{解析JSON}
    C -->|成功| D[保存到数据库]
    C -->|失败| E[仅保存原始文件]
    D --> F[返回成功响应]
    E --> F
```

**代码位置：** `custom/twitter_webhook/twitter_webhook.go`

#### 1.1.3 支持的数据格式

**标准格式：**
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

**字段说明：**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `push_type` | string | ✅ | 推送类型，`new_tweet` 表示新推文 |
| `user.id_str` | string | ✅ | 用户ID（字符串格式） |
| `user.screen_name` | string | ✅ | 用户昵称 |
| `tweet.tweet_id` | string | ✅ | 推文ID（唯一标识） |
| `tweet.text` | string | ✅ | 推文内容 |
| `tweet.publish_time` | int64 | ⚠️ | 推文发布时间（Unix时间戳） |
| `tweet.created_at` | int64 | ⚠️ | 推文创建时间（Unix时间戳） |

**注意：**
- 如果 `push_type` 为 `new_tweet` 且包含完整的 `tweet` 数据，系统会自动保存到数据库
- 即使格式不标准，原始数据也会保存到本地文件

#### 1.1.4 配置 Webhook 地址

**使用内网穿透（如 ngrok）：**
```bash
ngrok http 8080
```

获取公网地址，例如：
```
https://abc123.ngrok.io/api/webhook/twitter
```

---

## 第二部分：如何存储推特信息

### 2.1 本地文件存储

**说明：** 保存原始数据，便于查看和分析

**存储位置：** `webhook_data/`

**文件命名格式：**
```
时间戳_IP地址.json          # 原始数据
时间戳_IP地址.json.meta.json # 元数据
```

### 2.2 数据库存储

**说明：** 结构化存储，便于查询和使用

**表名：** `twitter_tweets`

**表结构：**
```sql
CREATE TABLE IF NOT EXISTS twitter_tweets (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    tweet_id VARCHAR(191) UNIQUE,           -- 推文ID（唯一）
    author_id VARCHAR(191),                 -- 作者ID
    author_username VARCHAR(255),           -- 作者用户名
    text TEXT,                              -- 推文内容
    created_at DATETIME NOT NULL,           -- 推文创建时间
    received_at DATETIME DEFAULT CURRENT_TIMESTAMP,  -- 接收时间
    raw_data JSON,                          -- 原始JSON数据
    INDEX idx_created_at (created_at),     -- 创建时间索引
    INDEX idx_received_at (received_at),   -- 接收时间索引
    INDEX idx_author_id (author_id)        -- 作者ID索引
);
```

### 2.3 存储流程

1. 解析 webhook 数据中的推文信息
2. 提取关键字段（tweet_id, author_id, text, created_at）
3. 将整个 payload 转换为 JSON 作为 raw_data
4. 使用 `ON DUPLICATE KEY UPDATE` 处理重复推文

**特点：**
- ✅ **去重**：相同 `tweet_id` 的推文只保存一次
- ✅ **更新**：如果推文已存在，更新其他字段和接收时间
- ✅ **完整数据**：保存原始 JSON 数据到 `raw_data` 字段

### 2.4 查询数据库

**查看最近N分钟的推文：**
```sql
SELECT * FROM twitter_tweets 
WHERE created_at >= DATE_SUB(NOW(), INTERVAL 30 MINUTE)
ORDER BY created_at DESC;
```

**查看特定作者的推文：**
```sql
SELECT * FROM twitter_tweets 
WHERE author_username = 'elonmusk'
ORDER BY created_at DESC;
```

**定期清理旧数据：**
```sql
-- 删除30天前的推文
DELETE FROM twitter_tweets 
WHERE received_at < DATE_SUB(NOW(), INTERVAL 30 DAY);
```

---

## 第三部分：如何混合到 AI 的 Prompt 中

### 3.1 整体流程

```mermaid
graph TD
    A[交易决策触发] --> B[获取市场数据]
    B --> C{是否有数据库实例?}
    C -->|是| D[获取推特数据]
    C -->|否| E[跳过推特数据]
    D --> F[构建User Prompt]
    E --> F
    F --> G[添加推特信息到Prompt]
    G --> H[调用AI API]
    H --> I[返回交易决策]
```

### 3.2 获取推特数据

#### 3.2.1 触发时机

**获取逻辑：**
1. 检查 `ctx.ScanIntervalMinutes`（扫描间隔，单位：分钟）
2. 调用 `database.GetRecentTwitterTweets(minutes)` 获取最近N分钟的推文
3. 将推文数据存储到 `ctx.TwitterTweets` 字段

**示例：**
- 如果 `ScanIntervalMinutes = 30`，则获取最近30分钟内的推文
- 如果 `ScanIntervalMinutes = 0`，则不获取推特数据

**返回数据结构：**
```go
type TwitterTweet struct {
    TweetID         string
    AuthorID        string
    AuthorUsername  string
    Text            string
    CreatedAt       time.Time
}
```

### 3.3 添加到 Prompt

#### 3.3.1 Prompt 构建位置

**在 Prompt 中的位置：**
- 位于市场数据之后
- 位于夏普比率之后
- 位于最终分隔线之前

---

**文档版本：** v1.0  
**创建日期：** 2025-12-08  Q
**维护者：** NOFX 开发团队

