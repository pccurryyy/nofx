# 市场深度数据模块

此模块为NOFX交易系统添加了币安测试网和主网的深度数据（Order Book）和盘口数据（Book Ticker）获取功能，并将这些数据集成到AI交易员的决策流程中。

## 功能特性

1. **深度数据获取**：获取指定交易对的买卖盘深度（支持5-1000档）
2. **最优买卖价**：获取实时最优买卖价和价差信息
3. **智能缓存**：5秒缓存机制，减少API调用
4. **测试网支持**：自动支持币安测试网和主网切换
5. **AI决策集成**：深度数据自动添加到AI的决策prompt中

## 文件结构

```
custom/market_depth/
├── README.md           # 本文件
├── depth.go            # 深度数据获取核心逻辑
├── integration.go       # 缓存和集成辅助函数
└── decision_hook.go     # 决策引擎集成函数
```

## 使用方法

### 1. 在决策引擎中集成深度数据

需要在 `decision/engine.go` 的 `buildUserPrompt` 函数中添加深度数据输出。

**修改位置**：在 `buildUserPrompt` 函数中，候选币种部分之后、夏普比率之前添加：

```go
// 在 decision/engine.go 的 buildUserPrompt 函数中
// 位置：第446行之后（候选币种输出之后）

// 添加深度数据（通过hook机制）
import (
    // ... 其他导入
    market_depth "nofx/custom/market_depth"
)

// 在 buildUserPrompt 函数中，第446行之后添加：
sb.WriteString("\n")

// 添加深度数据分析
depthInfo := market_depth.EnhanceDecisionContext(ctx)
if depthInfo != "" {
    sb.WriteString("## 📊 市场深度分析\n\n")
    sb.WriteString(depthInfo)
    sb.WriteString("\n")
}
```

### 2. 环境变量配置

确保 `.env` 文件中设置了测试网开关（如果需要使用测试网）：

```env
BINANCE_TESTNET=1  # 使用测试网，0或不设置则使用主网
```

## API说明

### GetDepth(symbol string, limit int) (*DepthData, error)

获取指定交易对的深度数据。

**参数**：
- `symbol`: 交易对符号（如 "BTCUSDT"）
- `limit`: 深度档位（5, 10, 20, 50, 100, 500, 1000）

**返回**：
- `DepthData`: 包含买卖盘深度、价差、买卖盘比例等信息

### GetBookTicker(symbol string) (*BookTicker, error)

获取最优买卖价。

**参数**：
- `symbol`: 交易对符号

**返回**：
- `BookTicker`: 包含最优买价、卖价、价差、中间价等信息

### GetDepthForSymbol(symbol string) (*DepthData, *BookTicker, error)

获取深度数据和最优买卖价（带缓存）。

**参数**：
- `symbol`: 交易对符号

**返回**：
- `DepthData`: 深度数据
- `BookTicker`: 最优买卖价
- `error`: 错误信息

### EnhanceDecisionContext(marketDataMap map[string]*market.Data) string

增强决策上下文，将深度数据格式化为字符串添加到AI prompt中。

**参数**：
- `marketDataMap`: 市场数据映射表（避免导入循环，不直接使用 `decision.Context`）

**返回**：
- 格式化后的深度数据字符串

**注意**：此函数接收 `MarketDataMap` 而不是整个 `Context`，以避免 `decision` 包和 `market_depth` 包之间的导入循环。

## 数据结构

### DepthData

```go
type DepthData struct {
    Symbol      string      // 交易对
    Bids        [][]float64 // 买单深度 [价格, 数量]
    Asks        [][]float64 // 卖单深度 [价格, 数量]
    BidDepth    float64     // 买盘总深度（USDT）
    AskDepth    float64     // 卖盘总深度（USDT）
    BidAskRatio float64     // 买卖盘比例
    Spread      float64     // 买卖价差
    SpreadPct   float64     // 买卖价差百分比
    UpdatedAt   time.Time   // 更新时间
}
```

### BookTicker

```go
type BookTicker struct {
    Symbol    string    // 交易对
    BidPrice  float64   // 最优买价
    BidQty    float64   // 最优买量
    AskPrice  float64   // 最优卖价
    AskQty    float64   // 最优卖量
    Spread    float64   // 价差
    SpreadPct float64   // 价差百分比
    MidPrice  float64   // 中间价
    UpdatedAt time.Time // 更新时间
}
```

## 验证深度数据是否正常工作

### 快速检查（推荐）

运行项目根目录下的检查脚本：
```powershell
.\check_depth_data.ps1
```

### 查看控制台日志

运行交易员时，控制台会显示：
- ✅ `成功获取 X 个币种的深度数据` - 表示深度数据获取成功
- ⚠️ `获取 XXX 深度数据失败: <错误>` - 表示获取失败

### 查看决策日志

决策日志保存在 `decision_logs/{trader_id}/` 目录下，打开最新的JSON文件，检查 `input_prompt` 字段是否包含：
- `## 📊 市场深度分析`
- `Order Book & Market Depth:`
- `Top 5 Bid Levels` 和 `Top 5 Ask Levels`

**详细验证方法**：请参考 [验证指南.md](./验证指南.md)

## 注意事项

1. **API限流**：币安API有请求频率限制，本模块使用5秒缓存机制来减少API调用
2. **错误处理**：深度数据获取失败不会影响主交易流程，只会记录日志
3. **测试网支持**：通过 `BINANCE_TESTNET` 环境变量自动切换
4. **性能优化**：使用并发获取深度数据和最优买卖价，提高响应速度

## 补丁说明

此模块需要最小化修改原代码。具体修改内容请参考 `补丁文件.md`。

