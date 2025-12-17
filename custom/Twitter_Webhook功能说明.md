# Twitter Webhook 功能说明文档

## 📋 文档概述

本文档详细说明 Twitter Webhook 功能的完整流程，包括如何获取推特信息、如何存储数据，以及如何将推特信息混合到 AI 的 prompt 中用于交易决策。

---

## 🎯 功能概述

Twitter Webhook 功能实现了从外部平台接收 Twitter 推文数据，并将其整合到 AI 交易决策系统中，为交易决策提供社交媒体情绪和市场信息支持。

**核心流程：**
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

**特点：**
- ✅ **无需认证**：可直接接收外部平台数据
- ✅ **支持任意格式**：自动保存原始数据
- ✅ **自动解析**：识别标准格式并保存到数据库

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

**关键函数：**
```go
func (h *Handler) HandleWebhook(c *gin.Context)
```

#### 1.1.3 支持的数据格式

**标准格式（推荐）：**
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

**重要说明：**
- ⚠️ **`push_type` 由外部平台设置**：`push_type` 字段是由**外部平台**（发送 webhook 的平台）在请求 JSON 中设置的，不是代码内部赋值的
- ✅ **代码只读取判断**：代码会读取 `push_type` 字段，当值为 `"new_tweet"` 且包含完整的 `tweet` 数据时，系统会自动保存到数据库
- ✅ **其他格式也保存**：即使 `push_type` 不是 `"new_tweet"` 或格式不标准，原始数据也会保存到本地文件

#### 1.1.4 配置 Webhook 地址

**本地开发：**
```
http://localhost:8080/api/webhook/twitter
```

**生产环境：**
```
https://your-domain.com/api/webhook/twitter
```

**使用内网穿透（如 ngrok）：**
```bash
# 启动 ngrok
ngrok http 8080

# 获取公网地址，例如：
# https://abc123.ngrok.io/api/webhook/twitter
```

**⚠️ 注意事项：**
- 内网穿透地址会变化，需要更新外部平台配置
- 确保服务器防火墙开放 8080 端口（或配置的端口）
- 生产环境建议使用 HTTPS

---

## 第二部分：如何存储推特信息

### 2.1 双重存储机制

系统采用**双重存储**策略，确保数据不丢失：

1. **本地文件存储**：保存原始数据，便于查看和分析
2. **数据库存储**：结构化存储，便于查询和使用

### 2.2 本地文件存储

#### 2.2.1 存储位置

**目录：** `webhook_data/`

**文件命名格式：**
```
时间戳_IP地址.json          # 原始数据
时间戳_IP地址.json.meta.json # 元数据
```

**示例：**
```
webhook_data/
├── 1733654400_192.168.1.100.json
├── 1733654400_192.168.1.100.json.meta.json
├── 1733654500_10.0.0.1.json
└── 1733654500_10.0.0.1.json.meta.json
```

#### 2.2.2 文件内容

**原始数据文件（`.json`）：**
```json
{
  "push_type": "new_tweet",
  "tweet": {
    "tweet_id": "1997949104442478603",
    "text": "推文内容...",
    ...
  },
  ...
}
```

**元数据文件（`.meta.json`）：**
```json
{
  "content_type": "application/json",
  "client_ip": "192.168.1.100",
  "received_at": "2025-12-08T10:00:00Z",
  "size": 1024
}
```

#### 2.2.3 查看本地文件

```bash
# 查看所有接收的数据
ls -lh webhook_data/

# 查看最新数据
ls -t webhook_data/*.json | head -5

# 查看文件内容
cat webhook_data/1733654400_192.168.1.100.json
```

### 2.3 数据库存储

#### 2.3.1 数据库表结构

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

#### 2.3.2 存储逻辑

**代码位置：** `config/database.go`

**关键函数：**
```go
func (d *Database) SaveTwitterTweet(
    tweetID, authorID, authorUsername, text string,
    createdAt time.Time, rawData string
) error
```

**存储流程：**
1. 解析 webhook 数据中的推文信息
2. 提取关键字段（tweet_id, author_id, text, created_at）
3. 将整个 payload 转换为 JSON 作为 raw_data
4. 使用 `ON DUPLICATE KEY UPDATE` 处理重复推文

**特点：**
- ✅ **去重**：相同 `tweet_id` 的推文只保存一次
- ✅ **更新**：如果推文已存在，更新其他字段和接收时间
- ✅ **完整数据**：保存原始 JSON 数据到 `raw_data` 字段

#### 2.3.3 查询数据库

**查看所有推文：**
```sql
USE nofx;
SELECT * FROM twitter_tweets 
ORDER BY received_at DESC 
LIMIT 10;
```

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

#### 2.3.4 数据清理建议

**定期清理旧数据：**
```sql
-- 删除30天前的推文
DELETE FROM twitter_tweets 
WHERE received_at < DATE_SUB(NOW(), INTERVAL 30 DAY);
```

**清理本地文件：**
```bash
# 删除7天前的文件
find webhook_data/ -name "*.json" -mtime +7 -delete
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

**代码位置：** `decision/engine.go`

**触发函数：**
```go
func GetFullDecisionWithCustomPrompt(
    ctx *Context, 
    mcpClient mcp.AIClient, 
    customPrompt string, 
    overrideBase bool, 
    templateName string, 
    database *config.Database  // 数据库实例
) (*FullDecision, error)
```

**触发条件：**
1. ✅ `database != nil`：提供了数据库实例
2. ✅ `ctx.ScanIntervalMinutes > 0`：扫描间隔大于0

**代码片段：**
```go
// 2. 获取推特数据（如果提供了数据库实例和扫描间隔）
if database != nil && ctx.ScanIntervalMinutes > 0 {
    if err := fetchTwitterDataForContext(ctx, database); err != nil {
        log.Printf("⚠️  获取推特数据失败: %v", err)
        // 不影响主流程，继续执行
    }
}
```

#### 3.2.2 获取逻辑

**代码位置：** `decision/engine.go`

**函数：**
```go
func fetchTwitterDataForContext(ctx *Context, database *config.Database) error
```

**获取逻辑：**
1. 检查 `ctx.ScanIntervalMinutes`（扫描间隔，单位：分钟）
2. 调用 `database.GetRecentTwitterTweets(minutes)` 获取最近N分钟的推文
3. 将推文数据存储到 `ctx.TwitterTweets` 字段

**示例：**
- 如果 `ScanIntervalMinutes = 30`，则获取最近30分钟内的推文
- 如果 `ScanIntervalMinutes = 0`，则不获取推特数据

#### 3.2.3 数据库查询

**代码位置：** `config/database.go`

**函数：**
```go
func (d *Database) GetRecentTwitterTweets(minutes int) ([]*TwitterTweet, error)
```

**查询逻辑：**
```sql
SELECT tweet_id, author_id, author_username, text, created_at
FROM twitter_tweets
WHERE created_at >= ?  -- 当前时间 - minutes分钟
ORDER BY created_at DESC
LIMIT 100  -- 最多返回100条
```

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

**代码位置：** `decision/engine.go`

**函数：**
```go
func buildUserPrompt(ctx *Context) string
```

#### 3.3.2 推特信息格式

**在 Prompt 中的位置：**
- 位于市场数据之后
- 位于夏普比率之后
- 位于最终分隔线之前

**格式示例：**
```
## 🐦 最近推特信息（最近30分钟）

**@elonmusk** (14:30:25):
BTC is going to the moon! 🚀

**@cz_binance** (14:25:10):
New listing announcement coming soon...

**@VitalikButerin** (14:20:05):
Ethereum 2.0 progress update...

... 还有 5 条推文未显示
```

#### 3.3.3 代码实现

**代码片段：**
```go
// 推特信息
if len(ctx.TwitterTweets) > 0 {
    sb.WriteString("## 🐦 最近推特信息（最近")
    sb.WriteString(fmt.Sprintf("%d分钟", ctx.ScanIntervalMinutes))
    sb.WriteString("）\n\n")
    
    for i, tweet := range ctx.TwitterTweets {
        if i >= 20 { // 最多显示20条推文，避免prompt过长
            sb.WriteString(fmt.Sprintf("... 还有 %d 条推文未显示\n", 
                len(ctx.TwitterTweets)-20))
            break
        }
        sb.WriteString(fmt.Sprintf("**@%s** (%s):\n", 
            tweet.AuthorUsername, 
            tweet.CreatedAt.Format("15:04:05")))
        sb.WriteString(fmt.Sprintf("%s\n\n", tweet.Text))
    }
    sb.WriteString("\n")
}
```

**限制说明：**
- ⚠️ **最多显示20条推文**：避免 prompt 过长导致 AI 处理变慢
- ⚠️ **按时间倒序**：最新的推文显示在最前面
- ⚠️ **包含时间信息**：显示推文发布时间（时:分:秒）

### 3.4 完整 Prompt 示例

**完整的 User Prompt 结构：**
```
时间: 2025-12-08 14:30:00 | 周期: #10 | 运行: 30分钟

BTC: 95000.00 (1h: +2.50%, 4h: +5.20%) | MACD: 0.1234 | RSI: 65.50

账户: 净值10000.00 | 余额8000.00 (80.0%) | 盈亏+5.20% | 保证金20.0% | 持仓2个

持仓：
1. BTCUSDT (做多) ...
2. ETHUSDT (做空) ...

候选币种：
1. SOLUSDT ...
2. ADAUSDT ...

## 📊 市场深度分析
...

## 📊 夏普比率: 1.25

## 🐦 最近推特信息（最近30分钟）

**@elonmusk** (14:30:25):
BTC is going to the moon! 🚀

**@cz_binance** (14:25:10):
New listing announcement coming soon...

---

现在请分析并输出决策（思维链 + JSON）
```

### 3.5 AI 如何使用推特信息

**AI 在决策时会考虑：**

1. **市场情绪**：
   - 正面推文可能暗示上涨趋势
   - 负面推文可能暗示下跌风险

2. **重要消息**：
   - 交易所公告（如新币上线）
   - 项目方重要更新
   - 监管政策变化

3. **KOL 观点**：
   - 知名交易员的观点
   - 项目创始人的发言
   - 行业专家的分析

4. **时间相关性**：
   - 最近的推文权重更高
   - 结合市场数据综合判断

**示例决策逻辑：**
```
如果看到大量关于某币种的正面推文 + 技术指标看涨 → 考虑开多
如果看到负面消息 + 技术指标看跌 → 考虑平仓或开空
```

---

## 第四部分：配置和使用

### 4.1 配置扫描间隔

**配置位置：** 交易员配置中的 `scan_interval_minutes` 字段

**说明：**
- 该值决定了获取多少分钟内的推文
- 例如：`scan_interval_minutes = 30` 表示获取最近30分钟的推文

**数据库字段：**
```sql
-- traders 表
scan_interval_minutes INTEGER DEFAULT 3
```

**代码使用：**
```go
ctx.ScanIntervalMinutes = traderConfig.ScanIntervalMinutes
```

### 4.2 验证功能

#### 4.2.1 测试 Webhook 接收

```bash
curl -X POST http://localhost:8080/api/webhook/twitter \
  -H "Content-Type: application/json" \
  -d '{
    "push_type": "new_tweet",
    "user": {
      "id_str": "123456",
      "screen_name": "testuser"
    },
    "tweet": {
      "tweet_id": "test123",
      "text": "测试推文内容",
      "publish_time": 1733654400
    }
  }'
```

**预期响应：**
```json
{
  "message": "数据接收成功，已保存到本地",
  "content_type": "application/json",
  "size": 150,
  "received_at": "2025-12-08 14:30:00",
  "parsed_successfully": true,
  "saved_to_database": true,
  "push_type": "new_tweet"
}
```

#### 4.2.2 验证数据存储

**检查本地文件：**
```bash
ls -lh webhook_data/
cat webhook_data/最新文件.json
```

**检查数据库：**
```sql
SELECT * FROM twitter_tweets 
ORDER BY received_at DESC 
LIMIT 5;
```

#### 4.2.3 验证 Prompt 集成

**查看日志：**
```
✅ 获取到 5 条推特推文（最近 30 分钟）
```

**查看决策日志中的 Prompt：**
- 在交易决策日志中应该能看到推特信息部分

---

## 第五部分：最佳实践

### 5.1 推文数据质量

**建议关注：**
- ✅ **KOL 推文**：知名交易员、项目方、交易所官方
- ✅ **重要消息**：项目更新、交易所公告、监管政策
- ✅ **市场情绪**：大量讨论某个币种的推文

**避免：**
- ❌ 垃圾推文（广告、机器人）
- ❌ 过时信息（超过扫描间隔的推文）
- ❌ 无关推文（与加密货币无关）

### 5.2 扫描间隔设置

**建议值：**
- **高频交易**：`scan_interval_minutes = 5-10`（获取最近5-10分钟）
- **常规交易**：`scan_interval_minutes = 30`（获取最近30分钟）
- **低频交易**：`scan_interval_minutes = 60`（获取最近1小时）

**考虑因素：**
- 推文更新频率
- 交易决策频率
- Prompt 长度限制（最多20条推文）

### 5.3 数据清理策略

**本地文件：**
- 建议保留最近7天的文件
- 定期清理：`find webhook_data/ -mtime +7 -delete`

**数据库：**
- 建议保留最近30天的推文
- 定期清理：`DELETE FROM twitter_tweets WHERE received_at < DATE_SUB(NOW(), INTERVAL 30 DAY)`

### 5.4 性能优化

**数据库索引：**
- ✅ `idx_created_at`：加速时间范围查询
- ✅ `idx_received_at`：加速接收时间查询
- ✅ `idx_author_id`：加速作者查询

**查询优化：**
- 限制返回数量（当前为100条）
- 使用时间索引加速查询
- 避免全表扫描

---

## 第六部分：故障排查

### 6.1 Webhook 接收失败

**问题：** 外部平台无法访问 webhook 地址

**排查步骤：**
1. 检查服务器是否运行：`curl http://localhost:8080/api/health`
2. 检查防火墙是否开放端口
3. 检查内网穿透是否正常（如使用 ngrok）
4. 查看服务器日志：`tail -f nofx.log`

### 6.2 数据未保存到数据库

**问题：** 推文数据只保存到本地文件，未保存到数据库

**可能原因：**
1. `push_type` 不是 `new_tweet`
2. `tweet` 字段缺失或格式错误
3. 数据库连接失败
4. 表结构未创建

**排查步骤：**
```sql
-- 检查表是否存在
SHOW TABLES LIKE 'twitter_tweets';

-- 检查表结构
DESC twitter_tweets;

-- 查看错误日志
tail -f nofx.log | grep "保存推文"
```

### 6.3 Prompt 中未显示推特信息

**问题：** AI 决策时没有推特信息

**可能原因：**
1. `database` 参数为 `nil`
2. `ScanIntervalMinutes` 为 0
3. 数据库中没有最近N分钟的推文
4. 获取推文时出错（查看日志）

**排查步骤：**
```go
// 检查代码中是否正确传递 database
GetFullDecisionWithCustomPrompt(ctx, mcpClient, "", false, "", database)

// 检查 ScanIntervalMinutes
fmt.Printf("ScanIntervalMinutes: %d\n", ctx.ScanIntervalMinutes)

// 检查数据库中的推文
SELECT COUNT(*) FROM twitter_tweets 
WHERE created_at >= DATE_SUB(NOW(), INTERVAL 30 MINUTE);
```

---

## 第七部分：相关文档

- [Twitter Webhook 补丁文档](./Twitter_Webhook补丁.md)
- [Twitter Webhook 模块 README](./twitter_webhook/README.md)
- [数据库迁移补丁](./数据库迁移补丁.md)
- [推特决策集成补丁](./推特决策集成补丁.md)

---

## 总结

Twitter Webhook 功能实现了从数据接收到 AI 应用的完整闭环：

1. **📥 接收**：通过 `/api/webhook/twitter` 端点接收推文数据
2. **💾 存储**：双重存储（本地文件 + 数据库）
3. **🤖 应用**：在 AI 决策时自动获取并混合到 prompt 中

**关键配置：**
- `scan_interval_minutes`：控制获取多少分钟内的推文
- 最多显示20条推文，避免 prompt 过长

**最佳实践：**
- 关注高质量推文（KOL、重要消息）
- 合理设置扫描间隔
- 定期清理旧数据

---

**文档版本：** v1.0  
**创建日期：** 2025-12-08  
**最后更新：** 2025-12-08  
**维护者：** NOFX 开发团队

