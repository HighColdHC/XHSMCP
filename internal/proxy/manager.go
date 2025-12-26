// Package proxy 代理管理器
package proxy

import (
	"fmt"

	"github.com/google/uuid"
)

// Manager 代理管理器
type Manager struct {
	repo Repository
}

// NewManager 创建代理管理器
func NewManager(repo Repository) *Manager {
	return &Manager{
		repo: repo,
	}
}

// CreateProxy 创建新代理
func (m *Manager) CreateProxy(req *CreateProxyRequest) (*Proxy, error) {
	id := uuid.New().String()

	proxy := &Proxy{
		ID:       id,
		Name:     req.Name,
		Type:     req.Type,
		Host:     req.Host,
		Port:     req.Port,
		Username: req.Username,
		Password: req.Password,
	}

	if err := m.repo.Create(proxy); err != nil {
		return nil, err
	}

	return proxy, nil
}

// GetProxy 获取代理
func (m *Manager) GetProxy(id string) (*Proxy, error) {
	return m.repo.GetByID(id)
}

// ListProxies 获取代理列表
func (m *Manager) ListProxies() ([]*Proxy, error) {
	return m.repo.List()
}

// UpdateProxy 更新代理
func (m *Manager) UpdateProxy(id string, req *UpdateProxyRequest) (*Proxy, error) {
	proxy, err := m.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		proxy.Name = req.Name
	}
	if req.Type != "" {
		proxy.Type = req.Type
	}
	if req.Host != "" {
		proxy.Host = req.Host
	}
	if req.Port > 0 {
		proxy.Port = req.Port
	}
	// 更新用户名密码（允许清空）
	if req.Username != "" || req.Password != "" {
		proxy.Username = req.Username
		proxy.Password = req.Password
	}

	if err := m.repo.Update(proxy); err != nil {
		return nil, err
	}

	return proxy, nil
}

// DeleteProxy 删除代理
func (m *Manager) DeleteProxy(id string) error {
	return m.repo.Delete(id)
}

// GetProxyURL 获取代理连接 URL
func (m *Manager) GetProxyURL(proxyID string) (string, error) {
	proxy, err := m.repo.GetByID(proxyID)
	if err != nil {
		return "", err
	}
	return proxy.GetURL(), nil
}

// GenerateFingerprintForAccount 为账号生成指纹
func (m *Manager) GenerateFingerprintForAccount(accountID string) *Fingerprint {
	return GenerateFingerprintForAccount(accountID)
}

// ValidateProxy 验证代理配置
func (m *Manager) ValidateProxy(proxyID string) error {
	proxy, err := m.repo.GetByID(proxyID)
	if err != nil {
		return err
	}

	// 基本验证
	if proxy.Host == "" {
		return fmt.Errorf("代理主机地址不能为空")
	}
	if proxy.Port <= 0 || proxy.Port > 65535 {
		return fmt.Errorf("代理端口无效")
	}

	return nil
}

// ProxyStats 代理统计
type ProxyStats struct {
	Total    int `json:"total"`     // 总数
	HTTP     int `json:"http"`      // HTTP 代理数
	HTTPS    int `json:"https"`     // HTTPS 代理数
	SOCKS5   int `json:"socks5"`    // SOCKS5 代理数
	WithAuth int `json:"with_auth"` // 带认证的代理数
}

// GetStats 获取代理统计
func (m *Manager) GetStats() (*ProxyStats, error) {
	proxies, err := m.repo.List()
	if err != nil {
		return nil, err
	}

	stats := &ProxyStats{}
	for _, p := range proxies {
		stats.Total++
		switch p.Type {
		case ProxyTypeHTTP:
			stats.HTTP++
		case ProxyTypeHTTPS:
			stats.HTTPS++
		case ProxyTypeSOCKS5:
			stats.SOCKS5++
		}
		if p.Username != "" {
			stats.WithAuth++
		}
	}

	return stats, nil
}
