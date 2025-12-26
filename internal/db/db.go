// Package db 提供 SQLite 数据库初始化和连接管理
package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite" // SQLite 驱动（纯 Go 实现）
)

var (
	// db 单例数据库连接
	db *sql.DB
	// once 确保只初始化一次
	once sync.Once
)

// GetDB 获取数据库连接单例
func GetDB() (*sql.DB, error) {
	var err error
	once.Do(func() {
		db, err = initDB()
	})
	return db, err
}

// initDB 初始化数据库
func initDB() (*sql.DB, error) {
	// 确保数据目录存在
	dataDir := getDataDir()
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	// 数据库文件路径
	dbPath := filepath.Join(dataDir, "xhs.db")

	// 打开数据库连接
	dsn := fmt.Sprintf("file:%s?cache=shared&mode=rwc", dbPath)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// 设置连接池参数
	conn.SetMaxOpenConns(1) // SQLite 写入并发限制
	conn.SetMaxIdleConns(1)

	// 验证连接
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("数据库连接失败: %w", err)
	}

	// 执行数据库迁移
	if err := runMigrations(conn); err != nil {
		return nil, fmt.Errorf("数据库迁移失败: %w", err)
	}

	return conn, nil
}

// Close 关闭数据库连接
func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

// getDataDir 获取数据存储目录
func getDataDir() string {
	// 优先使用环境变量
	if dir := os.Getenv("XHS_DATA_DIR"); dir != "" {
		return dir
	}

	// 默认使用项目根目录下的 data 文件夹
	return "data"
}
