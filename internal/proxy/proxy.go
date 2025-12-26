// Package proxy 提供代理和浏览器指纹管理功能
package proxy

import (
	"fmt"
	"math/rand"
	"time"
)

// ProxyType 代理类型
type ProxyType string

const (
	ProxyTypeHTTP   ProxyType = "http"   // HTTP 代理
	ProxyTypeHTTPS  ProxyType = "https"  // HTTPS 代理
	ProxyTypeSOCKS5 ProxyType = "socks5" // SOCKS5 代理
)

// Proxy 代理模型
type Proxy struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Type      ProxyType `json:"type" db:"type"`
	Host      string    `json:"host" db:"host"`
	Port      int       `json:"port" db:"port"`
	Username  string    `json:"username,omitempty" db:"username"`
	Password  string    `json:"password,omitempty" db:"password"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// GetURL 获取代理连接 URL
func (p *Proxy) GetURL() string {
	if p.Username != "" && p.Password != "" {
		return fmt.Sprintf("%s://%s:%s@%s:%d", p.Type, p.Username, p.Password, p.Host, p.Port)
	}
	return fmt.Sprintf("%s://%s:%d", p.Type, p.Host, p.Port)
}

// CreateProxyRequest 创建代理请求
type CreateProxyRequest struct {
	Name     string    `json:"name" binding:"required"`
	Type     ProxyType `json:"type" binding:"required,oneof=http https socks5"`
	Host     string    `json:"host" binding:"required"`
	Port     int       `json:"port" binding:"required,min=1,max=65535"`
	Username string    `json:"username"`
	Password string    `json:"password"`
}

// UpdateProxyRequest 更新代理请求
type UpdateProxyRequest struct {
	Name     string    `json:"name"`
	Type     ProxyType `json:"type" binding:"omitempty,oneof=http https socks5"`
	Host     string    `json:"host"`
	Port     int       `json:"port" binding:"omitempty,min=1,max=65535"`
	Username string    `json:"username"`
	Password string    `json:"password"`
}

// Fingerprint 浏览器指纹
type Fingerprint struct {
	UserAgent   string    `json:"user_agent"`
	Viewport    Viewport  `json:"viewport"`
	Language    string    `json:"language"`
	TimeZone    string    `json:"timezone"`
	WebDriver   bool      `json:"web_driver"`
	Platform    string    `json:"platform"`
	GeneratedAt time.Time `json:"generated_at"`
}

// Viewport 视口大小
type Viewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// FingerprintConfig 指纹生成配置
type FingerprintConfig struct {
	RandomUserAgent bool   `json:"random_user_agent"` // 是否随机 User-Agent
	RandomViewport  bool   `json:"random_viewport"`   // 是否随机视口大小
	Language        string `json:"language"`          // 语言，默认 zh-CN
	TimeZone        string `json:"timezone"`          // 时区，默认 Asia/Shanghai
}

// DefaultFingerprintConfig 默认指纹配置
var DefaultFingerprintConfig = FingerprintConfig{
	RandomUserAgent: true,
	RandomViewport:  true,
	Language:        "zh-CN",
	TimeZone:        "Asia/Shanghai",
}

// 常见 User-Agent 列表（模拟不同浏览器）
var commonUserAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:132.0) Gecko/20100101 Firefox/132.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.1 Safari/605.1.15",
}

// 常见视口大小
var commonViewports = []Viewport{
	{Width: 1920, Height: 1080},
	{Width: 1366, Height: 768},
	{Width: 1536, Height: 864},
	{Width: 1440, Height: 900},
	{Width: 2560, Height: 1440},
	{Width: 1680, Height: 1050},
}

// 常见语言列表
var commonLanguages = []string{
	"zh-CN", "zh-TW", "en-US", "en-GB", "ja-JP", "ko-KR",
}

// 常见时区列表
var commonTimezones = []string{
	"Asia/Shanghai", "Asia/Hong_Kong", "Asia/Tokyo", "Asia/Seoul",
	"America/New_York", "America/Los_Angeles", "Europe/London",
}

// 常见平台列表
var commonPlatforms = []string{
	"Win32", "MacIntel", "Linux x86_64",
}

// GenerateFingerprint 生成随机浏览器指纹
func GenerateFingerprint(config FingerprintConfig) *Fingerprint {
	fingerprint := &Fingerprint{
		GeneratedAt: time.Now(),
		Language:    config.Language,
		TimeZone:    config.TimeZone,
		WebDriver:   false, // 不暴露 WebDriver
	}

	// 随机 User-Agent
	if config.RandomUserAgent {
		fingerprint.UserAgent = commonUserAgents[rand.Intn(len(commonUserAgents))]
	} else {
		fingerprint.UserAgent = commonUserAgents[0]
	}

	// 随机视口大小
	if config.RandomViewport {
		fingerprint.Viewport = commonViewports[rand.Intn(len(commonViewports))]
	} else {
		fingerprint.Viewport = commonViewports[0]
	}

	// 随机平台
	fingerprint.Platform = commonPlatforms[rand.Intn(len(commonPlatforms))]

	return fingerprint
}

// GenerateFingerprintForAccount 为账号生成指纹
func GenerateFingerprintForAccount(accountID string) *Fingerprint {
	// 使用账号 ID 作为随机种子，确保同一账号每次生成相同指纹
	seed := hashString(accountID)
	rand.Seed(seed)

	return GenerateFingerprint(DefaultFingerprintConfig)
}

// hashString 将字符串转换为数字种子
func hashString(s string) int64 {
	hash := int64(0)
	for i, c := range s {
		hash = hash*31 + int64(c) + int64(i)
	}
	return hash
}

func init() {
	// 初始化随机种子
	rand.Seed(time.Now().UnixNano())
}
