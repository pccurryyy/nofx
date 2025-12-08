# 数据库迁移文档：SQLite → MySQL

本文档详细记录了从 SQLite 迁移到 MySQL 的所有改动、数据库存储结构、加密机制等信息。

---

## 目录

1. [迁移改动清单](#一迁移改动清单)
2. [数据库存储信息](#二数据库存储的信息)
3. [加密机制详解](#三加密机制详解)
4. [数据存储形式](#四数据存储形式总结)
5. [对称加密使用说明](#五对称加密使用说明)
6. [表结构优化和初始化逻辑增强的目标](#六表结构优化和初始化逻辑增强的目标)
7. [迁移后的优势](#七迁移后的优势)
8. [快速参考](#八快速参考)
9. [注意事项](#九注意事项)

---

## 一、迁移改动清单

### 1.1 数据库驱动和连接方式

**改动位置：**
- `config/database.go` (第 17 行)
- `main.go` (第 164-180 行)
- `scripts/migrate_encryption.go` (第 11 行)

**具体改动：**

```go
// 之前 (SQLite)
_ "modernc.org/sqlite"
db, err := sql.Open("sqlite", dbPath)  // dbPath 是文件路径，如 "config.db"

// 现在 (MySQL)
_ "github.com/go-sql-driver/mysql"
db, err := sql.Open("mysql", dsn)  // dsn 是连接串
```

**连接配置变化：**
- **SQLite**: 文件路径，自动创建文件
- **MySQL**: DSN 连接串，需要提前创建数据库
- 移除了 SQLite 特有的 `PRAGMA journal_mode=WAL` 和 `PRAGMA synchronous=FULL`
- 新增 MySQL 连接池配置（最大连接数、空闲连接数、连接生命周期）

**环境变量配置：**
```bash
export MYSQL_DSN="root:password@tcp(127.0.0.1:3306)/nofx?charset=utf8mb4&parseTime=True&loc=Local"
```

### 1.2 SQL 语法适配

**改动位置：** `config/database.go` 中所有 SQL 语句

**主要变化对照表：**

| SQLite 语法 | MySQL 语法 | 示例位置 |
|------------|-----------|---------|
| `TEXT PRIMARY KEY` | `VARCHAR(191) PRIMARY KEY` | 所有表的主键字段 |
| `INTEGER PRIMARY KEY AUTOINCREMENT` | `INT PRIMARY KEY AUTO_INCREMENT` | `user_signal_sources` 表 |
| `BOOLEAN DEFAULT 0` | `TINYINT(1) DEFAULT 0` | 所有布尔字段 |
| `REAL` | `DOUBLE` | `traders.initial_balance` |
| `INSERT OR IGNORE` | `INSERT IGNORE` | `initDefaultData()` |
| `INSERT OR REPLACE` | `REPLACE INTO` | `SetSystemConfig()` |
| `datetime('now')` | `NOW()` | 所有时间戳字段 |
| `CURRENT_TIMESTAMP` | `NOW()` 或 `CURRENT_TIMESTAMP` | 时间字段默认值 |
| 触发器自动更新 | `ON UPDATE CURRENT_TIMESTAMP` | 表定义中的 `updated_at` |

**特殊处理：**
- `system_config` 表的 `key` 字段在 MySQL 中是保留字，需要用反引号包裹：`` `key` ``
- 外键约束：MySQL 要求被引用字段必须有索引，`users.id` 作为主键自动满足

### 1.3 NULL 值处理

**改动位置：** `config/database.go` 中的 `GetAIModels()` 和 `GetExchanges()` 方法

**问题：** MySQL 中 `TEXT` 字段允许 `NULL`，Go 的 `sql.Scan` 无法直接将 `NULL` 扫描到 `string` 类型

**解决方案：** 在 SQL 查询中使用 `COALESCE` 函数

```sql
-- 之前
SELECT api_key FROM ai_models ...

-- 现在
SELECT COALESCE(api_key, '') as api_key FROM ai_models ...
```

### 1.4 表结构优化

**改动位置：** `config/database.go` 的 `createTables()` 方法

**主要改进：**
- `exchanges` 表改为复合主键 `PRIMARY KEY (id, user_id)`，支持同一交易所 ID 在不同用户下独立配置
- 添加了迁移函数 `migrateExchangesToCompositeKey()` 自动修复旧表结构
- 移除了 SQLite 特有的触发器（MySQL 使用 `ON UPDATE CURRENT_TIMESTAMP` 自动更新）

### 1.5 初始化逻辑增强

**改动位置：**
- `config/database.go` 的 `initDefaultData()` 方法
- `api/server.go` 的 `initUserDefaultConfigs()` 方法

**改进：**
- 确保 `default` 用户存在后再插入默认数据（避免外键约束失败）
- 新用户注册后自动复制默认的 AI 模型和交易所配置

---

## 二、数据库存储的信息

### 2.1 用户表 (`users`)

**存储内容：**
- `id`: 用户唯一标识（UUID）
- `email`: 邮箱地址（唯一）
- `password_hash`: 密码哈希值（bcrypt）
- `otp_secret`: OTP 密钥（Base32）
- `otp_verified`: OTP 是否已验证
- `created_at`, `updated_at`: 时间戳

**加密方式：** 密码使用 bcrypt 哈希，OTP 密钥为明文 Base32（用于生成二维码）

### 2.2 AI 模型配置表 (`ai_models`)

**存储内容：**
- `id`: 模型配置 ID（格式：`userID_provider` 或 `provider`）
- `user_id`: 所属用户 ID
- `name`: 模型显示名称（如 "DeepSeek"）
- `provider`: 提供商（如 "deepseek", "qwen"）
- `enabled`: 是否启用
- `api_key`: API 密钥（**加密存储**）
- `custom_api_url`: 自定义 API 地址
- `custom_model_name`: 自定义模型名称

**加密方式：** `api_key` 使用 **AES-256-GCM** 加密后存储

### 2.3 交易所配置表 (`exchanges`)

**存储内容：**
- `id`: 交易所 ID（如 "binance", "bybit"）
- `user_id`: 所属用户 ID
- `name`: 交易所显示名称
- `type`: 类型（"cex" 或 "dex"）
- `enabled`: 是否启用
- `api_key`: API Key（**加密存储**）
- `secret_key`: Secret Key（**加密存储**）
- `testnet`: 是否测试网
- `hyperliquid_wallet_addr`: Hyperliquid 钱包地址（明文）
- `aster_user`, `aster_signer`: Aster 用户信息（明文）
- `aster_private_key`: Aster 私钥（**加密存储**）
- `lighter_wallet_addr`: Lighter 钱包地址（明文）
- `lighter_private_key`: Lighter 私钥（**加密存储**）
- `lighter_api_key_private_key`: Lighter API Key 私钥（**加密存储**）

**加密方式：** `api_key`, `secret_key`, `aster_private_key`, `lighter_private_key`, `lighter_api_key_private_key` 使用 **AES-256-GCM** 加密

### 2.4 交易员配置表 (`traders`)

**存储内容：**
- `id`: 交易员 ID（格式：`exchangeID_modelID_uuid`）
- `user_id`: 所属用户 ID
- `name`: 交易员名称
- `ai_model_id`: 关联的 AI 模型 ID
- `exchange_id`: 关联的交易所 ID
- `initial_balance`: 初始资金（USDT）
- `scan_interval_minutes`: 扫描间隔（分钟）
- `is_running`: 是否运行中
- `btc_eth_leverage`: BTC/ETH 杠杆倍数
- `altcoin_leverage`: 山寨币杠杆倍数
- `trading_symbols`: 交易币种列表（逗号分隔）
- `use_coin_pool`: 是否使用币种池信号
- `use_oi_top`: 是否使用 OI Top 信号
- `custom_prompt`: 自定义交易策略 Prompt
- `override_base_prompt`: 是否覆盖基础 Prompt
- `system_prompt_template`: 系统 Prompt 模板名称
- `is_cross_margin`: 是否全仓模式

**加密方式：** 无敏感信息，均为明文

### 2.5 系统配置表 (`system_config`)

**存储内容：**
- `key`: 配置键名（如 "beta_mode", "api_server_port"）
- `value`: 配置值（JSON 字符串或普通字符串）
- `updated_at`: 更新时间

**加密方式：** 明文存储（系统配置不涉及敏感信息）

### 2.6 内测码表 (`beta_codes`)

**存储内容：**
- `code`: 内测码（主键）
- `used`: 是否已使用
- `used_by`: 使用者邮箱
- `used_at`: 使用时间

**加密方式：** 明文存储

### 2.7 用户信号源配置表 (`user_signal_sources`)

**存储内容：**
- `id`: 自增主键
- `user_id`: 用户 ID（唯一）
- `coin_pool_url`: 币种池 API URL
- `oi_top_url`: OI Top API URL

**加密方式：** 明文存储（URL 不涉及敏感信息）

---

## 三、加密机制详解

### 3.1 加密服务架构

**位置：** `crypto/` 目录

**加密流程：**
```
明文数据 → AES-256-GCM 加密 → Base64 编码 → 存储到数据库
数据库读取 → Base64 解码 → AES-256-GCM 解密 → 明文数据
```

### 3.2 密钥管理

**RSA 密钥对：**
- 位置：`secrets/rsa_key` (私钥), `secrets/rsa_key.pub` (公钥)
- 用途：前端到后端的混合加密（RSA-OAEP + AES-GCM）
- 格式：PEM，2048 位

**数据加密密钥：**
- 位置：环境变量 `DATA_ENCRYPTION_KEY` 或 `.env` 文件
- 用途：数据库字段级加密
- 格式：Base64 编码的 32 字节随机密钥
- 算法：AES-256-GCM

### 3.3 加密实现

**位置：** `config/database.go` 的 `encryptSensitiveData()` 和 `decryptSensitiveData()` 方法

**加密字段：**
- `ai_models.api_key`
- `exchanges.api_key`
- `exchanges.secret_key`
- `exchanges.aster_private_key`
- `exchanges.lighter_private_key`
- `exchanges.lighter_api_key_private_key`

**存储格式：**
```
加密后的数据格式：base64(encrypted_data) + 标识前缀
例如：ENC:v1:base64(nonce):base64(ciphertext)
```

**解密逻辑：**
```go
// 检查是否为加密格式
if !d.cryptoService.IsEncryptedStorageValue(encrypted) {
    return encrypted  // 兼容旧数据（未加密）
}
// 解密
decrypted, err := d.cryptoService.DecryptFromStorage(encrypted)
```

### 3.4 安全特性

- **字段级加密**：只对敏感字段加密，其他字段明文
- **向后兼容**：自动识别加密/未加密数据
- **降级处理**：解密失败时返回加密文本，避免程序崩溃
- **空值处理**：空字符串不加密，直接存储

---

## 四、数据存储形式总结

| 数据类型 | 存储形式 | 加密方式 | 示例 |
|---------|---------|---------|------|
| 密码 | bcrypt 哈希 | 单向哈希 | `$2a$10$...` |
| API Key/Secret | Base64 编码的密文 | AES-256-GCM | `ENC:v1:U2FsdGVkX1...` |
| 私钥 | Base64 编码的密文 | AES-256-GCM | `ENC:v1:U2FsdGVkX1...` |
| 钱包地址 | 明文字符串 | 无 | `0x1234...` |
| 配置值 | JSON 字符串或普通字符串 | 无 | `["BTCUSDT","ETHUSDT"]` |
| 时间戳 | DATETIME 格式 | 无 | `2025-12-08 12:00:00` |
| 布尔值 | TINYINT(1) | 无 | `0` 或 `1` |
| 数值 | DOUBLE/INTEGER | 无 | `1000.5`, `5` |

---

## 五、对称加密使用说明

### 5.1 对称加密的使用场景

项目**大量使用对称加密**，主要用于数据库字段级加密。

#### 场景 1：数据库字段级加密（主要用途）

**位置：** `crypto/encryption.go` 的 `EncryptForDatabase()` 和 `DecryptFromDatabase()` 方法

**算法：** **AES-256-GCM**（对称加密）

**实现代码：**
```go
// 加密（存储到数据库）
func (em *EncryptionManager) EncryptForDatabase(plaintext string) (string, error) {
    block, err := aes.NewCipher(em.masterKey)  // 使用主密钥（32字节）
    aesGCM, err := cipher.NewGCM(block)
    
    nonce := make([]byte, aesGCM.NonceSize())  // 生成随机 nonce
    ciphertext := aesGCM.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// 解密（从数据库读取）
func (em *EncryptionManager) DecryptFromDatabase(encryptedBase64 string) (string, error) {
    // 使用相同的 masterKey 解密
    block, err := aes.NewCipher(em.masterKey)
    aesGCM, err := cipher.NewGCM(block)
    plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
    return string(plaintext), nil
}
```

**特点：**
- ✅ 使用同一个密钥（`masterKey`）进行加密和解密
- ✅ 密钥长度：256 位（32 字节）
- ✅ 模式：GCM（Galois/Counter Mode），提供认证加密
- ✅ 每次加密使用随机 nonce，相同明文产生不同密文

#### 场景 2：存储加密（新版本）

**位置：** `crypto/crypto.go` 的 `EncryptForStorage()` 方法

**算法：** **AES-256-GCM**（对称加密）

**实现代码：**
```go
func (cs *CryptoService) EncryptForStorage(plaintext string) (string, error) {
    block, err := aes.NewCipher(cs.dataKey)  // 使用数据加密密钥
    gcm, err := cipher.NewGCM(block)
    
    nonce := make([]byte, gcm.NonceSize())
    ciphertext := gcm.Seal(nil, nonce, []byte(plaintext), nil)
    
    // 存储格式：ENC:v1:base64(nonce):base64(ciphertext)
    return storagePrefix + base64(nonce) + ":" + base64(ciphertext), nil
}
```

**存储格式：**
```
ENC:v1:base64(nonce):base64(ciphertext)
```

#### 场景 3：混合加密中的对称加密部分

**位置：** `crypto/crypto.go` 的 `DecryptPayload()` 方法

**流程：**
1. 使用 RSA-OAEP（非对称）解密 AES 密钥
2. 使用 AES-GCM（对称）解密实际数据

```go
// 1. RSA 解密 AES 密钥（非对称）
aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, cs.privateKey, wrappedKey, nil)

// 2. AES-GCM 解密数据（对称）
block, err := aes.NewCipher(aesKey)
gcm, err := cipher.NewGCM(block)
plaintext, err := gcm.Open(nil, iv, ciphertext, aad)
```

### 5.2 对称加密密钥管理

#### 数据库加密密钥（`masterKey` / `dataKey`）

**来源：** 环境变量 `DATA_ENCRYPTION_KEY`

**加载位置：** `crypto/crypto.go` 的 `loadDataKeyFromEnv()` 函数

**格式：** Base64 编码的 32 字节随机密钥

**示例：**
```bash
export DATA_ENCRYPTION_KEY="dGhpc2lzYXNlY3JldGtleWZvcmFlczI1NnRlc3Q="
```

**安全特性：**
- 密钥存储在环境变量中，不写入代码
- 32 字节 = 256 位，符合 AES-256 要求
- 支持密钥轮换（`RotateMasterKey()` 方法）

#### 密钥生成脚本

**位置：** `scripts/generate_data_key.sh`

**生成方式：**
```bash
# 生成 32 字节随机密钥，Base64 编码
openssl rand -base64 32
```

### 5.3 对称加密 vs 非对称加密对比

| 特性 | 对称加密（AES-256-GCM） | 非对称加密（RSA-OAEP） |
|------|----------------------|---------------------|
| **用途** | 数据库字段加密、大量数据加密 | 密钥交换、数字签名 |
| **密钥** | 同一个密钥（`masterKey`） | 密钥对（公钥/私钥） |
| **性能** | 快（适合大量数据） | 慢（只用于小数据） |
| **使用场景** | API Key、Secret Key、私钥存储 | 前端到后端的密钥交换 |
| **代码位置** | `crypto/encryption.go` | `crypto/crypto.go` |

### 5.4 对称加密总结

**项目大量使用了对称加密（AES-256-GCM）**，主要用于：

1. ✅ **数据库敏感字段加密**（API Key、Secret Key、私钥等）
2. ✅ **前端到后端传输加密中的数据加密部分**（密钥交换使用 RSA）

**对称加密的优势：**
- ✅ 性能好，适合加密大量数据
- ✅ 实现简单，密钥管理相对直接
- ✅ GCM 模式提供认证加密，防止篡改

**安全措施：**
- ✅ 密钥存储在环境变量中，不硬编码
- ✅ 每次加密使用随机 nonce，相同明文产生不同密文
- ✅ 支持密钥轮换机制

---

## 六、表结构优化和初始化逻辑增强的目标

### 6.1 为什么需要表结构优化？

#### 目标 1：支持真正的多用户系统

**问题背景：**
- SQLite 版本中，`exchanges` 表使用单一主键 `id`，意味着整个系统只能有一个 "binance" 配置
- 如果多个用户都想配置 Binance，会产生主键冲突
- 这限制了系统的多用户能力

**解决方案：**
```sql
-- 之前（SQLite 版本）
PRIMARY KEY (id)  -- 只能有一个 binance

-- 现在（MySQL 版本）
PRIMARY KEY (id, user_id)  -- 每个用户都可以有自己的 binance 配置
```

**实现效果：**
- ✅ 用户 A 可以配置自己的 Binance API Key
- ✅ 用户 B 可以配置自己的 Binance API Key
- ✅ 两个配置互不干扰，数据完全隔离
- ✅ 支持 SaaS 模式，每个用户独立管理自己的交易所配置

#### 目标 2：数据隔离和安全性

**问题背景：**
- 单一主键设计下，如果系统有多个用户，他们的配置会混在一起
- 无法保证用户 A 看不到用户 B 的配置
- 存在数据泄露风险

**解决方案：**
- 复合主键 `(id, user_id)` 确保每个用户的配置都是独立的
- 所有查询都带上 `user_id` 条件，确保数据隔离
- 数据库层面的外键约束保证数据完整性

**实现效果：**
```sql
-- 用户 A 只能看到自己的配置
SELECT * FROM exchanges WHERE user_id = 'user_a_id';

-- 用户 B 只能看到自己的配置
SELECT * FROM exchanges WHERE user_id = 'user_b_id';

-- 系统默认配置（所有用户共享的选项列表）
SELECT * FROM exchanges WHERE user_id = 'default';
```

#### 目标 3：支持用户自定义配置

**问题背景：**
- 不同用户可能使用不同的 API 端点
- 不同用户可能启用/禁用不同的交易所
- 需要支持用户级别的个性化配置

**解决方案：**
- 每个用户都有自己独立的配置记录
- 用户可以选择启用/禁用哪些交易所
- 用户可以为每个交易所配置自己的 API Key

**实现效果：**
- ✅ 用户 A 可以只启用 Binance，禁用其他交易所
- ✅ 用户 B 可以同时启用 Binance 和 Bybit
- ✅ 每个用户的配置互不影响

### 6.2 为什么需要初始化逻辑增强？

#### 目标 1：确保系统默认数据可用

**问题背景：**
- 新安装的系统是空数据库，没有任何 AI 模型或交易所选项
- 用户注册后，下拉菜单是空的，无法创建交易员
- 需要手动初始化默认数据，用户体验差

**解决方案：**
```go
// 在 initDefaultData() 中
// 1. 先确保 default 用户存在
INSERT IGNORE INTO users (id, email, ...) VALUES ('default', 'default@system', ...)

// 2. 再插入默认的 AI 模型和交易所配置
INSERT IGNORE INTO ai_models (id, user_id, ...) VALUES ('deepseek', 'default', ...)
INSERT IGNORE INTO exchanges (id, user_id, ...) VALUES ('binance', 'default', ...)
```

**实现效果：**
- ✅ 系统启动时自动创建默认配置
- ✅ 所有用户都能看到可用的 AI 模型和交易所选项
- ✅ 无需手动初始化，开箱即用

#### 目标 2：新用户快速上手

**问题背景：**
- 新用户注册后，需要手动添加每个 AI 模型和交易所配置
- 操作繁琐，容易遗漏
- 新用户不知道应该配置哪些选项

**解决方案：**
```go
// 在 initUserDefaultConfigs() 中
// 新用户注册后，自动复制默认配置
for _, model := range defaultModels {
    CreateAIModel(userID, userModelID, model.Name, model.Provider, false, "", "")
}
for _, exchange := range defaultExchanges {
    CreateExchange(userID, exchange.ID, exchange.Name, exchange.Type, false, "", "", ...)
}
```

**实现效果：**
- ✅ 新用户注册后，自动拥有所有可用的选项
- ✅ 用户只需要填写自己的 API Key，无需手动添加每个模型/交易所
- ✅ 降低使用门槛，提升用户体验

#### 目标 3：避免外键约束错误

**问题背景：**
- `ai_models` 和 `exchanges` 表有外键约束，引用 `users` 表
- 如果 `users` 表中没有 `default` 用户，插入默认数据会失败
- 导致系统初始化失败，程序无法启动

**解决方案：**
```go
// 在 initDefaultData() 开始时
// 确保 default 用户存在
_, err := d.db.Exec(`
    INSERT IGNORE INTO users (id, email, password_hash, otp_verified, ...)
    VALUES ('default', 'default@system', '', 1, ...)
`)
```

**实现效果：**
- ✅ 系统启动时自动创建 `default` 用户
- ✅ 避免外键约束错误
- ✅ 保证系统稳定启动

### 6.3 优化带来的整体收益

| 优化项 | 解决的问题 | 带来的收益 |
|--------|-----------|-----------|
| **复合主键** | 多用户配置冲突 | ✅ 支持 SaaS 多租户模式<br>✅ 数据完全隔离<br>✅ 每个用户独立配置 |
| **初始化逻辑** | 空数据库无法使用 | ✅ 开箱即用<br>✅ 自动创建默认选项<br>✅ 降低运维成本 |
| **用户默认配置** | 新用户上手困难 | ✅ 提升用户体验<br>✅ 减少配置步骤<br>✅ 降低使用门槛 |
| **外键约束** | 数据不一致 | ✅ 保证数据完整性<br>✅ 防止孤立数据<br>✅ 自动级联删除 |

### 6.4 实际应用场景

#### 场景 1：多用户 SaaS 平台

```
用户 A (user_a_id)
├── Binance API Key: sk-xxx-aaa
├── DeepSeek API Key: sk-yyy-aaa
└── 交易员配置: Trader_A1, Trader_A2

用户 B (user_b_id)
├── Binance API Key: sk-xxx-bbb
├── Bybit API Key: sk-zzz-bbb
└── 交易员配置: Trader_B1

系统默认 (default)
├── Binance (未配置 API Key，仅作为选项)
├── Bybit (未配置 API Key，仅作为选项)
└── DeepSeek (未配置 API Key，仅作为选项)
```

#### 场景 2：新用户注册流程

```
1. 用户注册 → 创建 users 表记录
2. 自动初始化 → 复制 default 用户的配置到新用户
3. 用户登录 → 看到所有可用的 AI 模型和交易所选项
4. 用户配置 → 只需填写自己的 API Key，无需手动添加选项
5. 创建交易员 → 选择已配置的模型和交易所
```

---

## 七、迁移后的优势

1. **性能提升**：MySQL 连接池和并发处理能力更强
2. **可扩展性**：支持分布式部署和主从复制
3. **数据安全**：外键约束保证数据完整性
4. **多用户支持**：复合主键支持同一交易所 ID 在不同用户下独立配置
5. **运维便利**：标准 SQL 语法，便于备份、迁移和监控

---

## 八、快速参考

### 7.1 创建 MySQL 数据库

```sql
CREATE DATABASE nofx DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 7.2 设置环境变量

**Linux/Mac:**
```bash
export MYSQL_DSN="root:password@tcp(127.0.0.1:3306)/nofx?charset=utf8mb4&parseTime=True&loc=Local"
```

**Windows PowerShell:**
```powershell
$env:MYSQL_DSN = "root:password@tcp(127.0.0.1:3306)/nofx?charset=utf8mb4&parseTime=True&loc=Local"
```

**Windows Git Bash:**
```bash
export MYSQL_DSN='root:password@tcp(127.0.0.1:3306)/nofx?charset=utf8mb4&parseTime=True&loc=Local'
```

### 7.3 查看数据库数据

```sql
USE nofx;

-- 查看所有用户
SELECT id, email, otp_verified, created_at FROM users;

-- 查看所有 AI 模型配置
SELECT id, user_id, name, provider, enabled, created_at FROM ai_models;

-- 查看所有交易所配置
SELECT id, user_id, name, type, enabled, created_at FROM exchanges;

-- 查看所有交易员配置
SELECT id, user_id, name, ai_model_id, exchange_id, is_running, created_at FROM traders;
```

---

## 九、注意事项

1. **密钥安全**：确保 `DATA_ENCRYPTION_KEY` 环境变量安全存储，不要提交到代码仓库
2. **数据库备份**：定期备份 MySQL 数据库，特别是生产环境
3. **连接池配置**：根据实际负载调整连接池参数（`SetMaxOpenConns`, `SetMaxIdleConns`）
4. **字符集**：确保使用 `utf8mb4` 字符集以支持完整的 Unicode（包括 emoji）
5. **外键约束**：MySQL 外键约束比 SQLite 更严格，确保数据完整性

---

**文档版本：** 1.0  
**最后更新：** 2025-12-08  
**维护者：** NOFX 开发团队

