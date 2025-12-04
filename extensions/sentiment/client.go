package sentiment

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

// SentimentData 舆论数据
type SentimentData struct {
	Symbol      string  `json:"symbol"`       // 币种符号，如 "BTCUSDT"
	Score       float64 `json:"score"`        // 情绪分数 (-1.0 到 1.0，负数=看跌，正数=看涨)
	Confidence  float64 `json:"confidence"`   // 置信度 (0.0 到 1.0)
	Source      string  `json:"source"`       // 数据来源，如 "twitter", "reddit", "news"
	Timestamp   int64   `json:"timestamp"`    // 时间戳（Unix秒）
	Summary     string  `json:"summary"`      // 简要摘要（可选）
	Trend       string  `json:"trend"`        // 趋势： "bullish", "bearish", "neutral"
	Volume      int     `json:"volume"`       // 提及量/讨论量（可选）
}

// Client 舆论数据客户端接口
type Client interface {
	// GetSentiment 获取指定币种的情绪数据
	GetSentiment(symbol string) (*SentimentData, error)
	
	// GetBatchSentiment 批量获取多个币种的情绪数据
	GetBatchSentiment(symbols []string) (map[string]*SentimentData, error)
	
	// IsEnabled 检查是否启用
	IsEnabled() bool
}

// APIClient 基于HTTP API的舆论客户端实现
type APIClient struct {
	apiURL     string
	apiKey     string
	enabled    bool
	httpClient *http.Client
	mu         sync.RWMutex
}

// NewAPIClient 创建新的API舆论客户端
func NewAPIClient(apiURL, apiKey string, enabled bool) *APIClient {
	if !enabled || apiURL == "" {
		return &APIClient{
			enabled: false,
		}
	}

	return &APIClient{
		apiURL:  apiURL,
		apiKey:  apiKey,
		enabled: true,
		httpClient: &http.Client{
			Timeout: 10 * time.Second, // 10秒超时
		},
	}
}

// IsEnabled 检查是否启用
func (c *APIClient) IsEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

// SetEnabled 设置启用状态
func (c *APIClient) SetEnabled(enabled bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = enabled
}

// SetAPIURL 设置API URL
func (c *APIClient) SetAPIURL(apiURL string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.apiURL = apiURL
	if apiURL == "" {
		c.enabled = false
	}
}

// SetAPIKey 设置API Key
func (c *APIClient) SetAPIKey(apiKey string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.apiKey = apiKey
}

// GetSentiment 获取单个币种的情绪数据
func (c *APIClient) GetSentiment(symbol string) (*SentimentData, error) {
	if !c.IsEnabled() {
		return nil, nil // 未启用时返回nil，不报错
	}

	// 构建请求URL
	// 假设API格式: GET /api/sentiment?symbol=BTCUSDT&api_key=xxx
	url := fmt.Sprintf("%s?symbol=%s", c.apiURL, symbol)
	if c.apiKey != "" {
		url += fmt.Sprintf("&api_key=%s", c.apiKey)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头
	req.Header.Set("Accept", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	}

	// 发送请求
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API返回错误状态码 %d: %s", resp.StatusCode, string(body))
	}

	// 解析响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var data SentimentData
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %w", err)
	}

	return &data, nil
}

// GetBatchSentiment 批量获取多个币种的情绪数据
func (c *APIClient) GetBatchSentiment(symbols []string) (map[string]*SentimentData, error) {
	if !c.IsEnabled() {
		return nil, nil // 未启用时返回nil
	}

	result := make(map[string]*SentimentData)
	
	// 并发获取，但限制并发数
	const maxConcurrency = 5
	semaphore := make(chan struct{}, maxConcurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, symbol := range symbols {
		wg.Add(1)
		go func(sym string) {
			defer wg.Done()
			
			// 获取信号量
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			data, err := c.GetSentiment(sym)
			if err != nil {
				log.Printf("⚠️  获取 %s 情绪数据失败: %v", sym, err)
				return
			}

			if data != nil {
				mu.Lock()
				result[sym] = data
				mu.Unlock()
			}
		}(symbol)
	}

	wg.Wait()
	return result, nil
}

// MockClient 模拟客户端（用于测试或演示）
type MockClient struct {
	enabled bool
	data    map[string]*SentimentData
}

// NewMockClient 创建模拟客户端
func NewMockClient(enabled bool) *MockClient {
	return &MockClient{
		enabled: enabled,
		data:    make(map[string]*SentimentData),
	}
}

// SetMockData 设置模拟数据
func (m *MockClient) SetMockData(symbol string, data *SentimentData) {
	if m.data == nil {
		m.data = make(map[string]*SentimentData)
	}
	m.data[symbol] = data
}

// IsEnabled 检查是否启用
func (m *MockClient) IsEnabled() bool {
	return m.enabled
}

// GetSentiment 获取模拟数据
func (m *MockClient) GetSentiment(symbol string) (*SentimentData, error) {
	if !m.enabled {
		return nil, nil
	}
	return m.data[symbol], nil
}

// GetBatchSentiment 批量获取模拟数据
func (m *MockClient) GetBatchSentiment(symbols []string) (map[string]*SentimentData, error) {
	if !m.enabled {
		return nil, nil
	}
	result := make(map[string]*SentimentData)
	for _, symbol := range symbols {
		if data, ok := m.data[symbol]; ok {
			result[symbol] = data
		}
	}
	return result, nil
}







