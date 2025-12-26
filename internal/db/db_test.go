// Package db 数据库测试
package db

import (
	"os"
	"sync"
	"testing"
)

// TestGetDB 测试数据库初始化
func TestGetDB(t *testing.T) {
	// 设置临时数据目录
	tmpDir := t.TempDir()
	os.Setenv("XHS_DATA_DIR", tmpDir)
	defer os.Unsetenv("XHS_DATA_DIR")

	// 重置单例
	once = *(*sync.Once)(new(sync.Once))

	// 获取数据库连接
	db, err := GetDB()
	if err != nil {
		t.Fatalf("获取数据库连接失败: %v", err)
	}
	defer db.Close()

	// 验证表是否创建成功
	tables := []string{"schema_migrations", "proxies", "accounts", "scheduled_tasks"}
	for _, table := range tables {
		var count int
		err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&count)
		if err != nil {
			t.Fatalf("查询表 %s 失败: %v", table, err)
		}
		if count != 1 {
			t.Errorf("表 %s 未创建", table)
		}
	}
}

// TestMigrations 测试迁移版本
func TestMigrations(t *testing.T) {
	// 设置临时数据目录
	tmpDir := t.TempDir()
	os.Setenv("XHS_DATA_DIR", tmpDir)
	defer os.Unsetenv("XHS_DATA_DIR")

	// 重置单例
	once = *(*sync.Once)(new(sync.Once))

	db, err := GetDB()
	if err != nil {
		t.Fatalf("获取数据库连接失败: %v", err)
	}
	defer db.Close()

	// 检查迁移版本
	var version int
	err = db.QueryRow("SELECT MAX(version) FROM schema_migrations").Scan(&version)
	if err != nil {
		t.Fatalf("获取迁移版本失败: %v", err)
	}

	// 应该有 3 个迁移
	expectedVersion := len(migrations)
	if version != expectedVersion {
		t.Errorf("期望迁移版本 %d，实际 %d", expectedVersion, version)
	}
}
