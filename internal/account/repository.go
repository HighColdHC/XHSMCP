// Package account 账号数据访问层
package account

import (
	"database/sql"
	"fmt"
	"time"
)

// Repository 账号数据访问接口
type Repository interface {
	Create(account *Account) error
	GetByID(id string) (*Account, error)
	List() ([]*Account, error)
	Update(account *Account) error
	Delete(id string) error
	UpdateStatus(id string, status AccountStatus) error
	BindProxy(id, proxyID string) error
	GetActiveAccounts() ([]*Account, error)
}

// repository 账号数据访问实现
type repository struct {
	db *sql.DB
}

// NewRepository 创建账号数据访问层
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// Create 创建账号
func (r *repository) Create(account *Account) error {
	query := `
		INSERT INTO accounts (id, name, cookie_path, proxy_id, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	now := time.Now()
	account.CreatedAt = now
	account.UpdatedAt = now

	result, err := r.db.Exec(query,
		account.ID,
		account.Name,
		account.CookiePath,
		account.ProxyID,
		account.Status,
		account.CreatedAt,
		account.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("创建账号失败: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("创建账号失败: 无行受影响")
	}

	return nil
}

// GetByID 根据 ID 获取账号
func (r *repository) GetByID(id string) (*Account, error) {
	query := `
		SELECT id, name, cookie_path, proxy_id, status, created_at, updated_at
		FROM accounts
		WHERE id = ?
	`
	account := &Account{}
	err := r.db.QueryRow(query, id).Scan(
		&account.ID,
		&account.Name,
		&account.CookiePath,
		&account.ProxyID,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("账号不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("查询账号失败: %w", err)
	}
	return account, nil
}

// List 获取所有账号
func (r *repository) List() ([]*Account, error) {
	query := `
		SELECT id, name, cookie_path, proxy_id, status, created_at, updated_at
		FROM accounts
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询账号列表失败: %w", err)
	}
	defer rows.Close()

	var accounts []*Account
	for rows.Next() {
		account := &Account{}
		err := rows.Scan(
			&account.ID,
			&account.Name,
			&account.CookiePath,
			&account.ProxyID,
			&account.Status,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描账号行失败: %w", err)
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}

// Update 更新账号
func (r *repository) Update(account *Account) error {
	query := `
		UPDATE accounts
		SET name = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	account.UpdatedAt = time.Now()

	result, err := r.db.Exec(query, account.Name, account.Status, account.UpdatedAt, account.ID)
	if err != nil {
		return fmt.Errorf("更新账号失败: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("账号不存在")
	}

	return nil
}

// Delete 删除账号
func (r *repository) Delete(id string) error {
	query := `DELETE FROM accounts WHERE id = ?`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("删除账号失败: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("账号不存在")
	}

	return nil
}

// UpdateStatus 更新账号状态
func (r *repository) UpdateStatus(id string, status AccountStatus) error {
	query := `UPDATE accounts SET status = ?, updated_at = ? WHERE id = ?`
	result, err := r.db.Exec(query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("更新账号状态失败: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("账号不存在")
	}

	return nil
}

// BindProxy 绑定代理
func (r *repository) BindProxy(id, proxyID string) error {
	query := `UPDATE accounts SET proxy_id = ?, updated_at = ? WHERE id = ?`
	result, err := r.db.Exec(query, proxyID, time.Now(), id)
	if err != nil {
		return fmt.Errorf("绑定代理失败: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("账号不存在")
	}

	return nil
}

// GetActiveAccounts 获取所有激活状态的账号
func (r *repository) GetActiveAccounts() ([]*Account, error) {
	query := `
		SELECT id, name, cookie_path, proxy_id, status, created_at, updated_at
		FROM accounts
		WHERE status = ?
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query, AccountStatusActive)
	if err != nil {
		return nil, fmt.Errorf("查询激活账号列表失败: %w", err)
	}
	defer rows.Close()

	var accounts []*Account
	for rows.Next() {
		account := &Account{}
		err := rows.Scan(
			&account.ID,
			&account.Name,
			&account.CookiePath,
			&account.ProxyID,
			&account.Status,
			&account.CreatedAt,
			&account.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描账号行失败: %w", err)
		}
		accounts = append(accounts, account)
	}

	return accounts, nil
}
