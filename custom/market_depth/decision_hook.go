package market_depth

import (
	"fmt"
	"log"
	"nofx/market"
	"strings"
)

// EnhanceDecisionContext 增强决策上下文，添加深度数据到prompt中
// 这个函数在BuildTradingContext中被调用，将深度数据添加到AI的输入prompt中
// 参数：marketDataMap - 市场数据映射表（避免导入循环）
func EnhanceDecisionContext(marketDataMap map[string]*market.Data) string {
	var depthInfo strings.Builder
	successCount := 0

	// 为每个有市场数据的币种获取深度数据
	depthSuccessCount := 0
	depthFailCount := 0
	tickerSuccessCount := 0
	tickerFailCount := 0

	for symbol, marketData := range marketDataMap {
		if marketData == nil {
			continue
		}

		// 获取深度数据（带缓存）
		// 注意：GetDepthForSymbol 内部已经记录了每个币种的详细日志
		depth, bookTicker, err := GetDepthForSymbol(symbol)
		
		// 统计深度数据获取情况
		if depth != nil {
			depthSuccessCount++
		} else {
			depthFailCount++
		}

		// 统计盘口数据获取情况
		if bookTicker != nil {
			tickerSuccessCount++
		} else {
			tickerFailCount++
		}

		// 如果两者都失败，记录错误（但不中断流程）
		if err != nil && depth == nil && bookTicker == nil {
			log.Printf("⚠️  %s 深度数据和盘口数据都获取失败: %v", symbol, err)
			continue
		}

		// 格式化深度数据（只要有其中一个成功就格式化）
		if depth != nil || bookTicker != nil {
			depthInfo.WriteString(fmt.Sprintf("\n### %s - Order Book Analysis\n\n", symbol))
			depthInfo.WriteString(FormatDepthData(depth, bookTicker))
			depthInfo.WriteString("\n")
			successCount++
		}
	}

	// 输出统计信息
	if depthSuccessCount > 0 || tickerSuccessCount > 0 {
		log.Printf("✅ 深度数据: 成功 %d 个，失败 %d 个", depthSuccessCount, depthFailCount)
		log.Printf("✅ 盘口数据: 成功 %d 个，失败 %d 个", tickerSuccessCount, tickerFailCount)
	}
	if successCount > 0 {
		log.Printf("✅ 成功获取 %d 个币种的深度/盘口数据", successCount)
	}

	return depthInfo.String()
}

