package instance

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// legacySchema 是加入 rcon_port 之前的 servers 表，用于验证老库自动补列。
const legacySchema = `CREATE TABLE servers (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	public_id     TEXT    NOT NULL UNIQUE,
	name          TEXT    NOT NULL,
	status        TEXT    NOT NULL DEFAULT 'installing',
	edition       TEXT,
	version       TEXT    NOT NULL DEFAULT '',
	jar_path      TEXT    NOT NULL DEFAULT '',
	java_bin      TEXT    NOT NULL DEFAULT '',
	java_args     TEXT    NOT NULL DEFAULT '',
	game_port     INTEGER NOT NULL DEFAULT 25565,
	instance_dir  TEXT    NOT NULL,
	auto_start    INTEGER NOT NULL DEFAULT 0,
	created_at    TEXT    NOT NULL,
	updated_at    TEXT    NOT NULL,
	deleted_at    TEXT,
	core_type     TEXT    NOT NULL DEFAULT '',
	memory_min_mb INTEGER NOT NULL DEFAULT 512,
	memory_max_mb INTEGER NOT NULL DEFAULT 1024
)`

// TestStoreMigratesLegacyDatabase 验证老库打开时补上 rcon_port 列，且默认值写入 25575。
func TestStoreMigratesLegacyDatabase(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "panel.sqlite")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("打开临时数据库: %v", err)
	}
	if _, err := db.Exec(legacySchema); err != nil {
		t.Fatalf("创建旧表: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO servers (public_id, name, instance_dir, created_at, updated_at)
		VALUES ('legacy-1', 'old', '/tmp/old', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("插入旧记录: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("关闭临时数据库: %v", err)
	}

	store := NewStore(path)
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("关闭存储: %v", err)
		}
	})

	items, err := store.List(ctx)
	if err != nil {
		t.Fatalf("读取旧库实例列表: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("实例数量 = %d, 期望 1", len(items))
	}
	if items[0].RconPort != 0 {
		t.Fatalf("旧记录 rcon_port = %d, 期望未启用（0）", items[0].RconPort)
	}

	if err := store.Create(ctx, &Instance{Name: "new", InstanceDir: "/tmp/new"}); err != nil {
		t.Fatalf("写入新实例: %v", err)
	}
	items, err = store.List(ctx)
	if err != nil {
		t.Fatalf("读取实例列表: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("实例数量 = %d, 期望 2", len(items))
	}
	if items[1].RconPort != 0 {
		t.Fatalf("新实例 rcon_port = %d, 期望未启用（0）", items[1].RconPort)
	}
}

// TestStoreCreateReusesRconPort 验证显式指定的 rcon_port 原样落库。
func TestStoreCreateReusesRconPort(t *testing.T) {
	ctx := t.Context()
	store := NewStore(filepath.Join(t.TempDir(), "panel.sqlite"))
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("关闭存储: %v", err)
		}
	})

	inst := &Instance{Name: "custom", InstanceDir: "/tmp/custom", RconPort: 25600}
	if err := store.Create(ctx, inst); err != nil {
		t.Fatalf("写入实例: %v", err)
	}
	items, err := store.List(ctx)
	if err != nil {
		t.Fatalf("读取实例列表: %v", err)
	}
	if len(items) != 1 || items[0].RconPort != 25600 {
		t.Fatalf("rcon_port = %+v, 期望 25600", items)
	}
}
