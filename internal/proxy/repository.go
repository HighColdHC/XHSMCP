// Package proxy 代理数据访问层
package proxy

import (
	"database/sql"
	"fmt"
	"time"
)

// Repository 代理数据访问接口
type Repository interface {
	Create(proxy *Proxy) error
	GetByID(id string) (*Proxy, error)
	List() ([]*Proxy, error)
	Update(proxy *Proxy) error
	Delete(id string) error
}

// repository 代理数据访问实现
type repository struct {
	db *sql.DB
}

// NewRepository 创建代理数据访问层
func NewRepository(db *sql.DB) Repository {
	return &repository{db: db}
}

// Create 创建代理
func (r *repository) Create(proxy *Proxy) error {
	query := `
		INSERT INTO proxies (id, name, type, host, port, username, password, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	proxy.CreatedAt = time.Now()

	result, err := r.db.Exec(query,
		proxy.ID,
		proxy.Name,
		proxy.Type,
		proxy.Host,
		proxy.Port,
		proxy.Username,
		proxy.Password,
		proxy.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("创建代理失败: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("创建代理失败: 无行受影响")
	}

	return nil
}

// GetByID 根据 ID 获取代理
func (r *repository) GetByID(id string) (*Proxy, error) {
	query := `
		SELECT id, name, type, host, port, username, password, created_at
		FROM proxies
		WHERE id = ?
	`
	proxy := &Proxy{}
	err := r.db.QueryRow(query, id).Scan(
		&proxy.ID,
		&proxy.Name,
		&proxy.Type,
		&proxy.Host,
		&proxy.Port,
		&proxy.Username,
		&proxy.Password,
		&proxy.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("代理不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("查询代理失败: %w", err)
	}
	return proxy, nil
}

// List 获取所有代理
func (r *repository) List() ([]*Proxy, error) {
	query := `
		SELECT id, name, type, host, port, username, password, created_at
		FROM proxies
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询代理列表失败: %w", err)
	}
	defer rows.Close()

	var proxies []*Proxy
	for rows.Next() {
		proxy := &Proxy{}
		err := rows.Scan(
			&proxy.ID,
			&proxy.Name,
			&proxy.Type,
			&proxy.Host,
			&proxy.Port,
			&proxy.Username,
			&proxy.Password,
			&proxy.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("扫描代理行失败: %w", err)
		}
		proxies = append(proxies, proxy)
	}

	return proxies, nil
}

// Update 更新代理
func (r *repository) Update(proxy *Proxy) error {
	query := `
		UPDATE proxies
		SET name = ?, type = ?, host = ?, port = ?, username = ?, password = ?
		WHERE id = ?
	`

	result, err := r.db.Exec(query, proxy.Name, proxy.Type, proxy.Host, proxy.Port, proxy.Username, proxy.Password, proxy.ID)
	if err != nil {
		return fmt.Errorf("更新代理失败: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("代理不存在")
	}

	return nil
}

// Delete 删除代理
func (r *repository) Delete(id string) error {
	query := `DELETE FROM proxies WHERE id = ?`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("删除代理失败: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("代理不存在")
	}

	return nil
}
