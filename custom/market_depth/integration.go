package market_depth

import (
	"fmt"
	"log"
	"sync"
	"time"
)

var (
	depthCache     = make(map[string]*DepthData)
	bookTickerCache = make(map[string]*BookTicker)
	cacheMutex     sync.RWMutex
	cacheTTL       = 5 * time.Second // 5秒缓存
)

// EnhanceMarketData 增强市场数据，添加深度和盘口信息
// 这个函数通过hook机制或者直接调用，将深度数据添加到市场数据中
// 注意：此函数当前未使用，保留作为扩展接口
func EnhanceMarketData(symbol string) error {
	// 此函数当前未使用，保留作为扩展接口
	// 实际使用 GetDepthForSymbol 函数来获取深度数据
	_, _, err := GetDepthForSymbol(symbol)
	return err
}

// GetDepthForSymbol 获取指定交易对的深度数据（带缓存）
// 返回: 深度数据, 盘口数据, 错误（如果两者都失败）
func GetDepthForSymbol(symbol string) (*DepthData, *BookTicker, error) {
	var depth *DepthData
	var bookTicker *BookTicker
	var depthErr, tickerErr error

	var wg sync.WaitGroup
	wg.Add(2)

	// 获取深度数据
	go func() {
		defer wg.Done()
		cacheMutex.RLock()
		cached, ok := depthCache[symbol]
		if ok && time.Since(cached.UpdatedAt) < cacheTTL {
			depth = cached
			cacheMutex.RUnlock()
			log.Printf("✅ 获取 %s 深度数据成功（缓存）", symbol)
			return
		}
		cacheMutex.RUnlock()

		d, err := GetDepth(symbol, 20)
		if err != nil {
			depthErr = err
			log.Printf("❌ 获取 %s 深度数据失败: %v", symbol, err)
			return
		}
		depth = d
		log.Printf("✅ 获取 %s 深度数据成功", symbol)

		cacheMutex.Lock()
		depthCache[symbol] = depth
		cacheMutex.Unlock()
	}()

	// 获取最优买卖价（盘口数据）
	go func() {
		defer wg.Done()
		cacheMutex.RLock()
		cached, ok := bookTickerCache[symbol]
		if ok && time.Since(cached.UpdatedAt) < cacheTTL {
			bookTicker = cached
			cacheMutex.RUnlock()
			log.Printf("✅ 获取 %s 盘口数据成功（缓存）", symbol)
			return
		}
		cacheMutex.RUnlock()

		bt, err := GetBookTicker(symbol)
		if err != nil {
			tickerErr = err
			log.Printf("❌ 获取 %s 盘口数据失败: %v", symbol, err)
			return
		}
		bookTicker = bt
		log.Printf("✅ 获取 %s 盘口数据成功", symbol)

		cacheMutex.Lock()
		bookTickerCache[symbol] = bookTicker
		cacheMutex.Unlock()
	}()

	wg.Wait()

	// 如果两者都失败，返回错误
	if depthErr != nil && tickerErr != nil {
		return nil, nil, fmt.Errorf("深度数据和盘口数据都获取失败: 深度=%v, 盘口=%v", depthErr, tickerErr)
	}

	// 如果只有深度数据失败，返回盘口数据
	if depthErr != nil {
		return nil, bookTicker, nil
	}

	// 如果只有盘口数据失败，返回深度数据
	if tickerErr != nil {
		return depth, nil, nil
	}

	// 两者都成功
	return depth, bookTicker, nil
}

