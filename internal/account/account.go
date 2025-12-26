// Package account 提供多账号管理功能
package account

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

// AccountStatus 账号状态
type AccountStatus string

const (
	AccountStatusActive  AccountStatus = "active"  // 正常
	AccountStatusBanned  AccountStatus = "banned"  // 封禁
	AccountStatusExpired AccountStatus = "expired" // 过期
)

// Account 账号模型
type Account struct {
	ID         string        `json:"id" db:"id"`
	Name       string        `json:"name" db:"name"`
	CookiePath string        `json:"cookie_path" db:"cookie_path"`
	ProxyID    *string       `json:"proxy_id,omitempty" db:"proxy_id"`
	Status     AccountStatus `json:"status" db:"status"`
	CreatedAt  time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time     `json:"updated_at" db:"updated_at"`
}

// Scan 实现 sql.Scanner 接口
func (a *Account) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("无法扫描 %T 到 Account", value)
	}
	return json.Unmarshal(bytes, a)
}

// Value 实现 driver.Valuer 接口
func (a Account) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// IsActive 检查账号是否激活状态
func (a *Account) IsActive() bool {
	return a.Status == AccountStatusActive
}

// CreateAccountRequest 创建账号请求
type CreateAccountRequest struct {
	Name string `json:"name" binding:"required"`
}

// UpdateAccountRequest 更新账号请求
type UpdateAccountRequest struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// BindProxyRequest 绑定代理请求
type BindProxyRequest struct {
	ProxyID string `json:"proxy_id" binding:"required"`
}

// LoginQRResponse 登录二维码响应
type LoginQRResponse struct {
	QRCode     string `json:"qr_code"`     // 二维码图片 URL 或 base64
	ExpiresIn  int    `json:"expires_in"`  // 过期时间（秒）
	LoginToken string `json:"login_token"` // 登录验证 token
}
