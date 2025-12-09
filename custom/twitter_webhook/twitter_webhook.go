package twitter_webhook

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"nofx/config"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler Twitter webhook处理器
type Handler struct {
	database *config.Database
	// 用于处理分段数据的缓冲区
	buffers map[string]*TweetBuffer
	mu      sync.RWMutex
}

// TweetBuffer 用于缓冲分段接收的推文数据
type TweetBuffer struct {
	Data      []byte
	Timestamp time.Time
	mu        sync.Mutex
}

// TwitterTweet Twitter推文数据结构（保留用于兼容）
type TwitterTweet struct {
	ID        string                 `json:"id"`
	AuthorID  string                 `json:"author_id,omitempty"`
	Text      string                 `json:"text"`
	CreatedAt string                 `json:"created_at"`
	Author    *TwitterUser           `json:"author,omitempty"`
	RawData   map[string]interface{} `json:"-"`
}

// TwitterUser Twitter用户信息（保留用于兼容）
type TwitterUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// WebhookPayload 接收到的webhook数据格式
type WebhookPayload struct {
	PushType string       `json:"push_type"`
	Title    string       `json:"title"`
	Content  string       `json:"content"`
	User     *PayloadUser `json:"user"`
	Tweet    *PayloadTweet `json:"tweet"`
}

// PayloadUser webhook中的用户信息
type PayloadUser struct {
	ID         int    `json:"id"`
	IDStr      string `json:"id_str"`
	Name       string `json:"name"`
	ScreenName string `json:"screen_name"`
}

// PayloadTweet webhook中的推文信息
type PayloadTweet struct {
	ID          int64   `json:"id"`
	TweetID     string  `json:"tweet_id"`
	UserID      string  `json:"user_id"`
	Text        string  `json:"text"`
	PublishTime int64   `json:"publish_time"`
	CreatedAt   int64   `json:"created_at"`
	MediaType   string  `json:"media_type"`
	Medias      []string `json:"medias"`
}

// NewHandler 创建Twitter webhook处理器
func NewHandler(database *config.Database) *Handler {
	return &Handler{
		database: database,
		buffers:  make(map[string]*TweetBuffer),
	}
}

// HandleWebhook 处理Twitter webhook请求
func (h *Handler) HandleWebhook(c *gin.Context) {
	// 支持POST请求
	if c.Request.Method != http.MethodPost {
		c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "只支持POST请求"})
		return
	}

	// 读取请求体（原始数据，不管什么格式）
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		log.Printf("❌ 读取webhook请求体失败: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "读取请求体失败"})
		return
	}

	// 获取请求信息
	contentType := c.GetHeader("Content-Type")
	clientIP := c.ClientIP()
	timestamp := time.Now()

	// 保存到本地文件（包含请求头信息）
	err = h.saveToLocalFileWithContext(c, body, contentType, clientIP, timestamp)
	if err != nil {
		log.Printf("⚠️ 保存到本地文件失败: %v", err)
		// 不返回错误，继续处理
	}

	// 记录接收信息
	log.Printf("📥 收到webhook数据: IP=%s, Content-Type=%s, 大小=%d字节", clientIP, contentType, len(body))

	// 尝试解析为webhook格式的JSON
	var payload WebhookPayload
	var parsedSuccessfully bool
	var savedToDB bool

	if strings.Contains(contentType, "application/json") || strings.Contains(contentType, "text/json") {
		if err := json.Unmarshal(body, &payload); err == nil {
			log.Printf("✅ 数据解析成功: push_type=%s", payload.PushType)
			parsedSuccessfully = true

			// 如果是新推文，保存到数据库
			if payload.PushType == "new_tweet" && payload.Tweet != nil {
				if err := h.saveWebhookTweet(&payload); err != nil {
					log.Printf("❌ 保存推文到数据库失败: %v", err)
				} else {
					savedToDB = true
					log.Printf("✅ 推文已保存到数据库: tweet_id=%s, author=%s", payload.Tweet.TweetID, payload.User.ScreenName)
				}
			}
		} else {
			log.Printf("⚠️ JSON解析失败: %v", err)
		}
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"message":           "数据接收成功，已保存到本地",
		"content_type":      contentType,
		"size":              len(body),
		"received_at":       timestamp.Format("2006-01-02 15:04:05"),
		"parsed_successfully": parsedSuccessfully,
		"saved_to_database":  savedToDB,
		"push_type":         payload.PushType,
	})
}

// saveToLocalFileWithContext 保存原始数据到本地文件（包含请求头信息）
func (h *Handler) saveToLocalFileWithContext(c *gin.Context, body []byte, contentType, clientIP string, timestamp time.Time) error {
	// 创建保存目录
	saveDir := "webhook_data"
	if err := os.MkdirAll(saveDir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 生成文件名：时间戳_IP_序号
	timeStr := timestamp.Format("2006-01-02_15-04-05")
	// 清理IP中的特殊字符
	cleanIP := strings.ReplaceAll(strings.ReplaceAll(clientIP, ":", "_"), ".", "_")
	
	// 确定文件扩展名
	ext := ".txt"
	if strings.Contains(contentType, "json") {
		ext = ".json"
	} else if strings.Contains(contentType, "xml") {
		ext = ".xml"
	}

	filename := fmt.Sprintf("%s_%s%s", timeStr, cleanIP, ext)
	filepath := filepath.Join(saveDir, filename)

	// 收集所有请求头
	headers := make(map[string]string)
	for key, values := range c.Request.Header {
		if len(values) > 0 {
			headers[key] = values[0] // 只取第一个值
		}
	}

	// 创建元数据文件（包含请求信息）
	metadata := map[string]interface{}{
		"timestamp":    timestamp.Format(time.RFC3339),
		"client_ip":    clientIP,
		"content_type": contentType,
		"method":       c.Request.Method,
		"url":          c.Request.URL.String(),
		"size":         len(body),
		"headers":      headers,
	}

	// 保存原始数据
	if err := os.WriteFile(filepath, body, 0644); err != nil {
		return fmt.Errorf("保存数据文件失败: %w", err)
	}

	// 保存元数据
	metadataJSON, _ := json.MarshalIndent(metadata, "", "  ")
	metadataFile := filepath + ".meta.json"
	if err := os.WriteFile(metadataFile, metadataJSON, 0644); err != nil {
		log.Printf("⚠️ 保存元数据失败: %v", err)
	}

	log.Printf("💾 数据已保存到: %s (大小: %d字节)", filepath, len(body))
	return nil
}

// saveWebhookTweet 保存webhook格式的推文到数据库
func (h *Handler) saveWebhookTweet(payload *WebhookPayload) error {
	if payload.Tweet == nil {
		return fmt.Errorf("推文数据为空")
	}

	// 解析时间（Unix时间戳）
	var createdAt time.Time
	if payload.Tweet.PublishTime > 0 {
		createdAt = time.Unix(payload.Tweet.PublishTime, 0)
	} else if payload.Tweet.CreatedAt > 0 {
		createdAt = time.Unix(payload.Tweet.CreatedAt, 0)
	} else {
		createdAt = time.Now()
	}

	// 获取作者信息
	authorID := ""
	authorUsername := ""
	if payload.User != nil {
		if payload.User.IDStr != "" {
			authorID = payload.User.IDStr
		} else {
			authorID = fmt.Sprintf("%d", payload.User.ID)
		}
		authorUsername = payload.User.ScreenName
		if authorUsername == "" {
			authorUsername = payload.User.Name
		}
	}

	// 如果没有从user获取，从tweet获取
	if authorID == "" && payload.Tweet.UserID != "" {
		authorID = payload.Tweet.UserID
	}

	// 将整个payload转换为JSON字符串作为原始数据
	rawDataJSON, _ := json.Marshal(payload)

	// 保存到数据库
	err := h.database.SaveTwitterTweet(
		payload.Tweet.TweetID,
		authorID,
		authorUsername,
		payload.Tweet.Text,
		createdAt,
		string(rawDataJSON),
	)

	if err != nil {
		return fmt.Errorf("保存到数据库失败: %w", err)
	}

	return nil
}

// CleanupBuffers 清理过期的缓冲区（定期调用）
func (h *Handler) CleanupBuffers() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		h.mu.Lock()
		for key, buffer := range h.buffers {
			if time.Since(buffer.Timestamp) > 30*time.Second {
				delete(h.buffers, key)
				log.Printf("🧹 清理过期缓冲区: %s", key)
			}
		}
		h.mu.Unlock()
	}
}




