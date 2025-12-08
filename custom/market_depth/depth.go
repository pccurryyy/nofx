package market_depth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// DepthData 深度数据结构
type DepthData struct {
	Symbol      string      `json:"symbol"`
	Bids        [][]float64  `json:"bids"`        // 买单深度 [价格, 数量]
	Asks        [][]float64  `json:"asks"`       // 卖单深度 [价格, 数量]
	BidDepth    float64     `json:"bid_depth"`   // 买盘总深度（USDT）
	AskDepth    float64     `json:"ask_depth"`   // 卖盘总深度（USDT）
	BidAskRatio float64     `json:"bid_ask_ratio"` // 买卖盘比例
	Spread      float64     `json:"spread"`      // 买卖价差
	SpreadPct   float64     `json:"spread_pct"`  // 买卖价差百分比
	UpdatedAt   time.Time   `json:"updated_at"`
}

// BookTicker 最优买卖价数据
type BookTicker struct {
	Symbol      string    `json:"symbol"`
	BidPrice    float64   `json:"bid_price"`    // 最优买价
	BidQty      float64   `json:"bid_qty"`      // 最优买量
	AskPrice    float64   `json:"ask_price"`    // 最优卖价
	AskQty      float64   `json:"ask_qty"`       // 最优卖量
	Spread      float64   `json:"spread"`       // 价差
	SpreadPct   float64   `json:"spread_pct"`   // 价差百分比
	MidPrice    float64   `json:"mid_price"`    // 中间价
	UpdatedAt   time.Time `json:"updated_at"`
}

// getBinanceBaseURL 获取币安BaseURL（支持测试网）
func getBinanceBaseURL() string {
	if os.Getenv("BINANCE_TESTNET") == "1" {
		return "https://testnet.binancefuture.com"
	}
	return "https://fapi.binance.com"
}

// GetDepth 获取指定交易对的深度数据
// limit: 深度档位 (5, 10, 20, 50, 100, 500, 1000)
func GetDepth(symbol string, limit int) (*DepthData, error) {
	if limit <= 0 {
		limit = 20 // 默认20档
	}
	if limit > 1000 {
		limit = 1000 // 最大1000档
	}

	baseURL := getBinanceBaseURL()
	url := fmt.Sprintf("%s/fapi/v1/depth?symbol=%s&limit=%d", baseURL, symbol, limit)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("获取深度数据失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API返回错误: %d, %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result struct {
		LastUpdateID int64           `json:"lastUpdateId"`
		Bids         [][]interface{} `json:"bids"`
		Asks         [][]interface{} `json:"asks"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析深度数据失败: %w", err)
	}

	// 转换bids和asks
	bids := make([][]float64, 0, len(result.Bids))
	bidDepth := 0.0
	for _, bid := range result.Bids {
		if len(bid) < 2 {
			continue
		}
		price, _ := strconv.ParseFloat(bid[0].(string), 64)
		qty, _ := strconv.ParseFloat(bid[1].(string), 64)
		bids = append(bids, []float64{price, qty})
		bidDepth += price * qty // 累计买盘深度（USDT）
	}

	asks := make([][]float64, 0, len(result.Asks))
	askDepth := 0.0
	for _, ask := range result.Asks {
		if len(ask) < 2 {
			continue
		}
		price, _ := strconv.ParseFloat(ask[0].(string), 64)
		qty, _ := strconv.ParseFloat(ask[1].(string), 64)
		asks = append(asks, []float64{price, qty})
		askDepth += price * qty // 累计卖盘深度（USDT）
	}

	// 计算买卖盘比例
	bidAskRatio := 0.0
	if askDepth > 0 {
		bidAskRatio = bidDepth / askDepth
	}

	// 计算价差
	spread := 0.0
	spreadPct := 0.0
	if len(bids) > 0 && len(asks) > 0 {
		bestBid := bids[0][0]
		bestAsk := asks[0][0]
		spread = bestAsk - bestBid
		if bestBid > 0 {
			spreadPct = (spread / bestBid) * 100
		}
	}

	return &DepthData{
		Symbol:      symbol,
		Bids:        bids,
		Asks:        asks,
		BidDepth:    bidDepth,
		AskDepth:    askDepth,
		BidAskRatio: bidAskRatio,
		Spread:      spread,
		SpreadPct:   spreadPct,
		UpdatedAt:   time.Now(),
	}, nil
}

// GetBookTicker 获取最优买卖价
func GetBookTicker(symbol string) (*BookTicker, error) {
	baseURL := getBinanceBaseURL()
	url := fmt.Sprintf("%s/fapi/v1/ticker/bookTicker?symbol=%s", baseURL, symbol)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("获取最优买卖价失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API返回错误: %d, %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result struct {
		Symbol   string `json:"symbol"`
		BidPrice string `json:"bidPrice"`
		BidQty   string `json:"bidQty"`
		AskPrice string `json:"askPrice"`
		AskQty   string `json:"askQty"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析最优买卖价失败: %w", err)
	}

	bidPrice, _ := strconv.ParseFloat(result.BidPrice, 64)
	bidQty, _ := strconv.ParseFloat(result.BidQty, 64)
	askPrice, _ := strconv.ParseFloat(result.AskPrice, 64)
	askQty, _ := strconv.ParseFloat(result.AskQty, 64)

	// 计算价差
	spread := askPrice - bidPrice
	spreadPct := 0.0
	if bidPrice > 0 {
		spreadPct = (spread / bidPrice) * 100
	}

	// 计算中间价
	midPrice := (bidPrice + askPrice) / 2

	return &BookTicker{
		Symbol:    result.Symbol,
		BidPrice:  bidPrice,
		BidQty:    bidQty,
		AskPrice:  askPrice,
		AskQty:     askQty,
		Spread:    spread,
		SpreadPct: spreadPct,
		MidPrice:  midPrice,
		UpdatedAt: time.Now(),
	}, nil
}

// FormatDepthData 格式化深度数据为字符串（用于AI prompt）
func FormatDepthData(depth *DepthData, bookTicker *BookTicker) string {
	if depth == nil && bookTicker == nil {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("Order Book & Market Depth:\n\n")

	if bookTicker != nil {
		sb.WriteString(fmt.Sprintf("Best Bid: %s @ %s\n", 
			formatPrice(bookTicker.BidPrice), formatQty(bookTicker.BidQty)))
		sb.WriteString(fmt.Sprintf("Best Ask: %s @ %s\n", 
			formatPrice(bookTicker.AskPrice), formatQty(bookTicker.AskQty)))
		sb.WriteString(fmt.Sprintf("Mid Price: %s\n", formatPrice(bookTicker.MidPrice)))
		sb.WriteString(fmt.Sprintf("Spread: %s (%.4f%%)\n\n", 
			formatPrice(bookTicker.Spread), bookTicker.SpreadPct))
	}

	if depth != nil {
		// 显示前10档深度
		sb.WriteString("Top 10 Bid Levels:\n")
		for i := 0; i < len(depth.Bids) && i < 10; i++ {
			sb.WriteString(fmt.Sprintf("  %s @ %s (Depth: %s USDT)\n",
				formatPrice(depth.Bids[i][0]), formatQty(depth.Bids[i][1]),
				formatPrice(depth.Bids[i][0]*depth.Bids[i][1])))
		}

		sb.WriteString("\nTop 10 Ask Levels:\n")
		for i := 0; i < len(depth.Asks) && i < 10; i++ {
			sb.WriteString(fmt.Sprintf("  %s @ %s (Depth: %s USDT)\n",
				formatPrice(depth.Asks[i][0]), formatQty(depth.Asks[i][1]),
				formatPrice(depth.Asks[i][0]*depth.Asks[i][1])))
		}

		// 显示价格变动0.5%范围内的深度分布
		if bookTicker != nil && bookTicker.MidPrice > 0 {
			rangeLimit := 0.005 // 0.5%
			sb.WriteString(fmt.Sprintf("\nDepth Distribution within %.1f%% Range:\n", rangeLimit*100))

			// 计算买单分布
			var bidRangeDepth float64
			var bidRangeCount int
			minBid := bookTicker.MidPrice * (1 - rangeLimit)
			for _, bid := range depth.Bids {
				if bid[0] >= minBid {
					bidRangeDepth += bid[0] * bid[1]
					bidRangeCount++
				}
			}
			sb.WriteString(fmt.Sprintf("  Bids (%.2f - %.2f): %s USDT (%d levels)\n",
				minBid, bookTicker.MidPrice, formatPrice(bidRangeDepth), bidRangeCount))

			// 计算卖单分布
			var askRangeDepth float64
			var askRangeCount int
			maxAsk := bookTicker.MidPrice * (1 + rangeLimit)
			for _, ask := range depth.Asks {
				if ask[0] <= maxAsk {
					askRangeDepth += ask[0] * ask[1]
					askRangeCount++
				}
			}
			sb.WriteString(fmt.Sprintf("  Asks (%.2f - %.2f): %s USDT (%d levels)\n",
				bookTicker.MidPrice, maxAsk, formatPrice(askRangeDepth), askRangeCount))
				
			// 0.5%范围内的买卖压力对比
			if askRangeDepth > 0 {
				ratio := bidRangeDepth / askRangeDepth
				sb.WriteString(fmt.Sprintf("  Range Bid/Ask Ratio: %.3f\n", ratio))
			}
		}

		sb.WriteString(fmt.Sprintf("\nTotal Bid Depth: %s USDT\n", formatPrice(depth.BidDepth)))
		sb.WriteString(fmt.Sprintf("Total Ask Depth: %s USDT\n", formatPrice(depth.AskDepth)))
		sb.WriteString(fmt.Sprintf("Bid/Ask Ratio: %.3f\n", depth.BidAskRatio))
		
		if depth.BidAskRatio > 1.2 {
			sb.WriteString("  → Strong buying pressure (bid depth > ask depth)\n")
		} else if depth.BidAskRatio < 0.8 {
			sb.WriteString("  → Strong selling pressure (ask depth > bid depth)\n")
		} else {
			sb.WriteString("  → Balanced market depth\n")
		}
	}

	return sb.String()
}

// formatPrice 格式化价格
func formatPrice(price float64) string {
	if price < 0.0001 {
		return fmt.Sprintf("%.8f", price)
	} else if price < 0.01 {
		return fmt.Sprintf("%.6f", price)
	} else if price < 1.0 {
		return fmt.Sprintf("%.4f", price)
	} else if price < 100 {
		return fmt.Sprintf("%.4f", price)
	}
	return fmt.Sprintf("%.2f", price)
}

// formatQty 格式化数量
func formatQty(qty float64) string {
	if qty < 0.0001 {
		return fmt.Sprintf("%.8f", qty)
	} else if qty < 0.01 {
		return fmt.Sprintf("%.6f", qty)
	} else if qty < 1.0 {
		return fmt.Sprintf("%.4f", qty)
	}
	return fmt.Sprintf("%.2f", qty)
}

