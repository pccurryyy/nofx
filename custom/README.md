# 自定义模块目录

此目录用于存放自定义修改，避免开源项目更新时被覆盖。

## 📁 目录结构

```
custom/
├── README.md                    # 本说明文件
├── 补丁文件.md                  # ⭐ 统一补丁文件（包含所有功能的补丁说明）
├── 数据库迁移补丁.md            # SQLite → MySQL 迁移补丁
├── Twitter_Webhook补丁.md        # Twitter Webhook功能补丁
├── 推特决策集成补丁.md          # 推特信息集成到AI决策流程补丁
├── testnet/                     # 测试网相关配置
│   └── README.md                # 测试网模块详细说明
├── market_depth/                # 市场深度数据功能
│   ├── README.md                # 深度数据模块详细说明
│   └── 验证指南.md              # 深度数据验证指南
└── twitter_webhook/             # Twitter Webhook功能
    ├── README.md                # Webhook模块详细说明
    └── twitter_webhook.go       # Webhook处理器实现
```

## 🎯 使用目的

当开源项目 `nofx` 更新时，此目录中的自定义代码不会被覆盖，可以安全地进行以下操作：

- ✅ 从上游仓库拉取更新
- ✅ 合并上游代码变更
- ✅ 保持自定义功能独立

## ⚠️ 重要提示

**当前实现方式**：在原始代码文件中添加少量代码来实现自定义功能。每个功能都是最小化修改，只添加必要的代码。

**每次更新后**：需要重新应用补丁。请参考各个功能的补丁文档 ⭐ **必读** 中的详细说明。

## 📝 当前自定义功能

### 1. Twitter Webhook 功能

**位置**: `custom/twitter_webhook/`

**功能**: 接收Twitter推文数据的webhook端点，自动保存原始数据到本地文件，并解析保存到MySQL数据库。

**需要修改的文件**:
1. `api/server.go` - 添加webhook路由和处理器（~10行）
2. `config/database.go` - 添加数据库表和方法（~30行）

**详细说明**: 请查看 [Twitter_Webhook补丁.md](./Twitter_Webhook补丁.md) 和 [twitter_webhook/README.md](./twitter_webhook/README.md)

**启用方法**:
1. 按照 [Twitter_Webhook补丁.md](./Twitter_Webhook补丁.md) 中的说明修改代码
2. Webhook地址：`POST /api/webhook/twitter`（无需认证）

### 2. Binance 测试网支持

**位置**: `custom/testnet/`

**功能**: 通过最小化代码修改（3 个文件，共 9 行代码）提供 Binance 测试网支持。

**需要修改的文件**:
1. `market/api_client.go` - 添加 `os` 导入 + 修改 `getBinanceBaseURL()` 函数
2. `market/websocket_client.go` - 添加 `os` 导入 + 修改 `getBinanceWSURL()` 函数
3. `trader/binance_futures.go` - 添加 `os` 导入 + 在 `NewFuturesTrader()` 中添加测试网支持

**详细说明**: 请查看 [testnet/README.md](./testnet/README.md)

**启用方法**:
1. 按照 [补丁文件.md](./补丁文件.md) 中的说明修改代码
2. 在 `.env` 文件中设置：`BINANCE_TESTNET=1`

### 3. 市场深度数据功能

**位置**: `custom/market_depth/`

**功能**: 获取币安测试网和主网的深度数据（Order Book）和盘口数据（Book Ticker），并将这些数据集成到AI交易员的决策流程中。

**需要修改的文件**:
1. `decision/engine.go` - 添加 `market_depth` 导入 + 在 `buildUserPrompt()` 中添加深度数据输出（6行）

**详细说明**: 请查看 [market_depth/README.md](./market_depth/README.md)

**启用方法**:
1. 按照 [补丁文件.md](./补丁文件.md) 中的说明修改代码
2. 深度数据会自动获取并添加到AI的决策prompt中

### 4. 推特决策集成功能

**位置**: `custom/推特决策集成补丁.md`

**功能**: 将推特推文数据集成到AI交易决策流程中，AI在做交易决策时会参考最近N分钟内的推特信息（N = scan_interval_minutes）。

**需要修改的文件**:
1. `config/database.go` - 添加 `TwitterTweet` 结构体和 `GetRecentTwitterTweets` 方法（~50行）
2. `decision/engine.go` - 集成推特数据到决策流程，修改函数签名，添加推特信息展示（~80行）
3. `trader/auto_trader.go` - 传递扫描间隔和数据库实例（~15行）

**详细说明**: 请查看 [推特决策集成补丁.md](./推特决策集成补丁.md)

**启用方法**:
1. 按照 [推特决策集成补丁.md](./推特决策集成补丁.md) 中的说明修改代码
2. 确保 `twitter_tweets` 表已创建（通常由 Twitter Webhook 功能创建）
3. 确保交易员配置中设置了 `scan_interval_minutes`（前端默认3分钟）
4. 推特信息会自动获取并添加到AI的决策prompt中

## 🔧 更新后重新应用补丁

每次从开源项目更新后：

1. **打开统一补丁文件**：
   - 📄 [补丁文件.md](./补丁文件.md) ⭐ **必读**
   - 此文件包含所有功能的补丁说明

2. **应用补丁**：
   - 手动方式：按照补丁文件中的详细说明逐个修改文件
   - 自动方式：使用补丁文件中的 PowerShell 脚本快速应用

3. **验证**：
   - 运行 `go build` 验证编译
   - 检查功能是否正常工作

**修改统计**：
- 总共需要修改 **9 个文件**
- 总共需要添加 **~200 行代码**
- 包含 **4 个功能**：Twitter Webhook + 测试网支持 + 深度数据集成 + 推特决策集成

## ⚠️ 注意事项

- 补丁文件记录了所有需要修改的位置和代码
- 建议将补丁文件保存，以便快速重新应用
- 所有修改都是最小化的，只添加必要的代码
- 确保 `.env` 文件在 `.gitignore` 中，避免泄露密钥

## 📚 相关文档

### 使用指南（重要！）
- 📄 [使用指南.md](./使用指南.md) ⭐ **必读** - 完整的系统使用指南，包括数据库配置、服务启动、ngrok 配置等

### 统一补丁文件（重要！）
- 📄 [补丁文件.md](./补丁文件.md) ⭐ **必读** - 包含所有功能的补丁说明

### Twitter Webhook功能
- 📄 [Twitter Webhook补丁文档](./Twitter_Webhook补丁.md) - 详细的源码修改说明
- [Webhook模块详细说明](./twitter_webhook/README.md)

### 测试网功能
- [测试网模块详细说明](./testnet/README.md)

### 市场深度数据功能
- [深度数据模块详细说明](./market_depth/README.md)
- [深度数据验证指南](./market_depth/验证指南.md)

### 推特决策集成功能
- 📄 [推特决策集成补丁.md](./推特决策集成补丁.md) - 详细的源码修改说明
- 需要先启用 Twitter Webhook 功能以获取推特数据
