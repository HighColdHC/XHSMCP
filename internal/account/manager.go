// Package account 账号管理器
package account

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// Manager 账号管理器
type Manager struct {
	repo    Repository
	dataDir string
}

// NewManager 创建账号管理器
func NewManager(repo Repository, dataDir string) *Manager {
	if dataDir == "" {
		dataDir = "data/accounts"
	}
	return &Manager{
		repo:    repo,
		dataDir: dataDir,
	}
}

// CreateAccount 创建新账号
func (m *Manager) CreateAccount(req *CreateAccountRequest) (*Account, error) {
	// 生成账号 ID
	id := uuid.New().String()

	// 创建账号 Cookie 存储目录
	cookiePath, err := m.createCookiePath(id)
	if err != nil {
		return nil, fmt.Errorf("创建 Cookie 目录失败: %w", err)
	}

	account := &Account{
		ID:         id,
		Name:       req.Name,
		CookiePath: cookiePath,
		Status:     AccountStatusActive,
	}

	if err := m.repo.Create(account); err != nil {
		return nil, err
	}

	return account, nil
}

// GetAccount 获取账号
func (m *Manager) GetAccount(id string) (*Account, error) {
	return m.repo.GetByID(id)
}

// ListAccounts 获取账号列表
func (m *Manager) ListAccounts() ([]*Account, error) {
	return m.repo.List()
}

// UpdateAccount 更新账号
func (m *Manager) UpdateAccount(id string, req *UpdateAccountRequest) (*Account, error) {
	account, err := m.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		account.Name = req.Name
	}
	if req.Status != "" {
		account.Status = AccountStatus(req.Status)
	}

	if err := m.repo.Update(account); err != nil {
		return nil, err
	}

	return account, nil
}

// DeleteAccount 删除账号
func (m *Manager) DeleteAccount(id string) error {
	// 先获取账号信息
	account, err := m.repo.GetByID(id)
	if err != nil {
		return err
	}

	// 删除数据库记录
	if err := m.repo.Delete(id); err != nil {
		return err
	}

	// 删除 Cookie 文件
	_ = os.Remove(account.CookiePath)

	return nil
}

// BindProxy 绑定代理到账号
func (m *Manager) BindProxy(accountID, proxyID string) error {
	return m.repo.BindProxy(accountID, proxyID)
}

// UnbindProxy 解绑账号代理
func (m *Manager) UnbindProxy(accountID string) error {
	return m.repo.BindProxy(accountID, "")
}

// GetLoginQRCode 获取登录二维码
func (m *Manager) GetLoginQRCode(accountID string) (*LoginQRResponse, error) {
	// 验证账号存在
	_, err := m.repo.GetByID(accountID)
	if err != nil {
		return nil, err
	}

	// TODO: 调用小红书登录接口获取二维码
	// 这里先返回模拟数据
	return &LoginQRResponse{
		QRCode:     "https://example.com/qrcode/" + accountID,
		ExpiresIn:  300,
		LoginToken: uuid.New().String(),
	}, nil
}

// GetActiveAccounts 获取激活状态的账号列表
func (m *Manager) GetActiveAccounts() ([]*Account, error) {
	return m.repo.GetActiveAccounts()
}

// createCookiePath 创建账号 Cookie 文件路径
func (m *Manager) createCookiePath(accountID string) (string, error) {
	// 确保目录存在
	if err := os.MkdirAll(m.dataDir, 0755); err != nil {
		return "", err
	}

	// Cookie 文件命名: {accountID}.json
	filename := fmt.Sprintf("%s.json", accountID)
	return filepath.Join(m.dataDir, filename), nil
}

// GetAccountCookieFile 获取账号 Cookie 文件路径
func (m *Manager) GetAccountCookieFile(accountID string) (string, error) {
	account, err := m.repo.GetByID(accountID)
	if err != nil {
		return "", err
	}
	return account.CookiePath, nil
}

// ValidateAccount 验证账号是否可用
func (m *Manager) ValidateAccount(accountID string) error {
	account, err := m.repo.GetByID(accountID)
	if err != nil {
		return err
	}

	if !account.IsActive() {
		return fmt.Errorf("账号状态异常: %s", account.Status)
	}

	// 检查 Cookie 文件是否存在
	if _, err := os.Stat(account.CookiePath); os.IsNotExist(err) {
		return fmt.Errorf("Cookie 文件不存在")
	}

	return nil
}

// UpdateAccountStatus 更新账号状态
func (m *Manager) UpdateAccountStatus(accountID string, status AccountStatus) error {
	return m.repo.UpdateStatus(accountID, status)
}

// AccountStats 账号统计
type AccountStats struct {
	Total   int `json:"total"`   // 总数
	Active  int `json:"active"`  // 激活数
	Banned  int `json:"banned"`  // 封禁数
	Expired int `json:"expired"` // 过期数
}

// GetStats 获取账号统计
func (m *Manager) GetStats() (*AccountStats, error) {
	accounts, err := m.repo.List()
	if err != nil {
		return nil, err
	}

	stats := &AccountStats{}
	for _, acc := range accounts {
		stats.Total++
		switch acc.Status {
		case AccountStatusActive:
			stats.Active++
		case AccountStatusBanned:
			stats.Banned++
		case AccountStatusExpired:
			stats.Expired++
		}
	}

	return stats, nil
}
