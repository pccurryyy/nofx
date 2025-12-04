# Binance 测试网支持模块

## 📋 功能说明

此模块提供 Binance 测试网（Testnet）支持，允许在测试环境中安全地进行交易测试，无需使用真实资金。

## 🚀 使用方法

### 1. 应用补丁

每次从开源项目更新后，需要重新应用补丁。请参考 [补丁文件.md](./补丁文件.md) 中的详细说明。

**快速总结**：需要在 3 个文件中各添加 2-3 行代码：
- `market/api_client.go` - 添加 `os` 导入 + 修改 `getBinanceBaseURL()` 函数
- `market/websocket_client.go` - 添加 `os` 导入 + 修改 `getBinanceWSURL()` 函数  
- `trader/binance_futures.go` - 添加 `os` 导入 + 在 `NewFuturesTrader()` 中添加测试网支持

### 2. 启用测试网

在项目根目录的 `.env` 文件中添加：

```env
BINANCE_TESTNET=1
```

### 3. 禁用测试网（使用正式网）

在 `.env` 文件中移除或设置为：

```env
BINANCE_TESTNET=0
```

或者直接删除该环境变量。

## 🔧 技术实现

### 修改的文件

1. **market/api_client.go**
   - 添加 `os` 包导入
   - 修改 `getBinanceBaseURL()` 函数，根据环境变量返回测试网或正式网 URL

2. **market/websocket_client.go**
   - 添加 `os` 包导入
   - 修改 `getBinanceWSURL()` 函数，根据环境变量返回测试网或正式网 URL

3. **trader/binance_futures.go**
   - 添加 `os` 包导入
   - 在 `NewFuturesTrader()` 函数中，根据环境变量设置 `client.BaseURL`

### 代码逻辑

所有修改都遵循相同的模式：

```go
if os.Getenv("BINANCE_TESTNET") == "1" {
    // 使用测试网 URL
    return "https://testnet.binancefuture.com"
}
// 使用正式网 URL
return "https://fapi.binance.com"
```

## 📍 影响的模块

以下模块已支持测试网：

1. **market/api_client.go**
   - ✅ `GetExchangeInfo()` - 交易所信息
   - ✅ `GetKlines()` - K线数据
   - ✅ `GetCurrentPrice()` - 当前价格
   - ✅ `getOpenInterestData()` - 持仓量数据（通过 `getBinanceBaseURL()`）
   - ✅ `getFundingRate()` - 资金费率（通过 `getBinanceBaseURL()`）

2. **market/websocket_client.go**
   - ✅ `Connect()` - WebSocket 连接
   - ✅ 所有 WebSocket 数据流

3. **trader/binance_futures.go**
   - ✅ `NewFuturesTrader()` - 交易器初始化
   - ✅ 所有交易操作（下单、平仓、查询等）

## ⚠️ 重要提示

1. **测试网限制**:
   - 测试网使用虚拟资金，不会产生真实交易
   - 测试网的数据可能与正式网有差异
   - 测试网的 API 限制可能与正式网不同

2. **API 密钥**:
   - 测试网需要单独的 API 密钥（从 Binance 测试网获取）
   - 测试网 API 密钥与正式网密钥不同
   - 在 `.env` 中配置测试网 API 密钥

3. **环境变量**:
   - 确保 `.env` 文件在 `.gitignore` 中，避免泄露密钥
   - 重启服务后环境变量才会生效

4. **更新后重新应用补丁**:
   - 每次从开源项目更新后，需要重新应用补丁
   - 参考 [补丁文件.md](./补丁文件.md) 中的详细说明
   - 建议将补丁文件保存，以便快速重新应用

## 🔗 相关链接

- [Binance 测试网文档](https://testnet.binancefuture.com/)
- [获取测试网 API 密钥](https://testnet.binancefuture.com/)
- [补丁文件说明](./补丁文件.md) ⭐ **必读**

## 📝 更新日志

- **2025-01**: 初始版本，通过最小化代码修改支持 Binance 测试网

---

**注意**：此实现方式需要在原始代码中添加少量代码（共 9 行）。每次更新后需要重新应用补丁。
