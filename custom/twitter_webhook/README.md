# Twitter Webhook 功能模块

此模块提供Twitter推文数据的webhook接收和存储功能。

## 📋 功能概述

- ✅ 接收任意格式的webhook数据
- ✅ 自动保存原始数据到本地文件（`webhook_data`目录）
- ✅ 解析并保存推文到MySQL数据库
- ✅ 支持分段数据接收
- ✅ 自动清理过期缓冲区

## 📁 文件结构

```
custom/twitter_webhook/
└── twitter_webhook.go    # Webhook处理器实现
```

## 🔧 需要修改的源码文件

根据 [Twitter Webhook补丁文档](../Twitter_Webhook补丁.md)，需要修改以下文件：

1. **`api/server.go`** - 添加webhook路由（3处修改）
2. **`config/database.go`** - 添加数据库表和方法（2处修改）

## 📊 数据存储

### 本地文件存储

- **位置**: `webhook_data/` 目录
- **格式**: `时间戳_IP地址.json` + `.meta.json`（元数据）
- **用途**: 用于查看和分析原始数据

### 数据库存储

- **表名**: `twitter_tweets`
- **字段**:
  - `tweet_id`: 推文ID（唯一）
  - `author_id`: 作者ID
  - `author_username`: 作者用户名
  - `text`: 推文内容
  - `created_at`: 推文创建时间
  - `received_at`: 接收时间
  - `raw_data`: 原始JSON数据

## 🌐 Webhook地址

```
POST /api/webhook/twitter
```

**无需认证**，可直接接收外部平台数据。

## 📝 数据格式

支持的数据格式：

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
    "created_at": 1765183295
  }
}
```

## 🔍 查看数据

### 查看本地文件

```bash
# 查看所有接收的数据
ls webhook_data/

# 查看最新数据
cat webhook_data/最新文件名.json
```

### 查看数据库

```sql
USE nofx;

-- 查看所有推文
SELECT * FROM twitter_tweets ORDER BY received_at DESC;

-- 查看最新10条
SELECT * FROM twitter_tweets ORDER BY received_at DESC LIMIT 10;
```

## ⚙️ 配置说明

无需额外配置，功能自动启用。

## 📚 相关文档

- [Twitter Webhook补丁文档](../Twitter_Webhook补丁.md) - 详细的源码修改说明












