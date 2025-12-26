// Package db 提供数据库迁移功能
package db

import (
	"database/sql"
	"fmt"
)

// migrations 数据库迁移脚本列表
// 每个迁移包含版本号和对应的 SQL 语句
var migrations = []struct {
	version int
	sql     string
}{
	{
		version: 1,
		sql: `
-- 创建代理表
CREATE TABLE IF NOT EXISTS proxies (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	type TEXT NOT NULL CHECK(type IN ('http', 'https', 'socks5')),
	host TEXT NOT NULL,
	port INTEGER NOT NULL,
	username TEXT,
	password TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`,
	},
	{
		version: 2,
		sql: `
-- 创建账号表
CREATE TABLE IF NOT EXISTS accounts (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	cookie_path TEXT NOT NULL,
	proxy_id TEXT,
	status TEXT DEFAULT 'active' CHECK(status IN ('active', 'banned', 'expired')),
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (proxy_id) REFERENCES proxies(id) ON DELETE SET NULL
);

-- 创建账号索引
CREATE INDEX IF NOT EXISTS idx_accounts_status ON accounts(status);
`,
	},
	{
		version: 3,
		sql: `
-- 创建定时任务表
CREATE TABLE IF NOT EXISTS scheduled_tasks (
	id TEXT PRIMARY KEY,
	account_id TEXT NOT NULL,
	type TEXT NOT NULL CHECK(type IN ('post_image', 'post_video')),
	payload TEXT NOT NULL,
	scheduled_at DATETIME NOT NULL,
	status TEXT DEFAULT 'pending' CHECK(status IN ('pending', 'running', 'completed', 'failed', 'cancelled')),
	retry_count INTEGER DEFAULT 0,
	error_message TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	completed_at DATETIME,
	FOREIGN KEY (account_id) REFERENCES accounts(id) ON DELETE CASCADE
);

-- 创建任务索引
CREATE INDEX IF NOT EXISTS idx_scheduled_tasks_account_id ON scheduled_tasks(account_id);
CREATE INDEX IF NOT EXISTS idx_scheduled_tasks_status ON scheduled_tasks(status);
CREATE INDEX IF NOT EXISTS idx_scheduled_tasks_scheduled_at ON scheduled_tasks(scheduled_at);
`,
	},
}

// runMigrations 执行数据库迁移
func runMigrations(db *sql.DB) error {
	// 创建迁移版本跟踪表
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		return fmt.Errorf("创建迁移表失败: %w", err)
	}

	// 获取已应用的迁移版本
	currentVersion, err := getCurrentVersion(db)
	if err != nil {
		return fmt.Errorf("获取当前版本失败: %w", err)
	}

	// 执行未应用的迁移
	for _, m := range migrations {
		if m.version <= currentVersion {
			continue // 已应用，跳过
		}

		// 开启事务
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("开启事务失败: %w", err)
		}

		// 执行迁移 SQL
		if _, err := tx.Exec(m.sql); err != nil {
			tx.Rollback()
			return fmt.Errorf("执行迁移 v%d 失败: %w", m.version, err)
		}

		// 记录迁移版本
		if _, err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", m.version); err != nil {
			tx.Rollback()
			return fmt.Errorf("记录迁移版本 v%d 失败: %w", m.version, err)
		}

		// 提交事务
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("提交迁移 v%d 失败: %w", m.version, err)
		}
	}

	return nil
}

// getCurrentVersion 获取当前数据库版本
func getCurrentVersion(db *sql.DB) (int, error) {
	var version int
	err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version)
	if err != nil {
		return 0, err
	}
	return version, nil
}
