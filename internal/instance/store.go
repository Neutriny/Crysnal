package instance

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"crysnal/internal/storage"

	_ "modernc.org/sqlite"
)

// DBFile 是实例数据库文件名，位于 CrysnalData/Configs 下。
const DBFile = "panel.sqlite"

// ErrDuplicateName 表示已存在同名实例。
var ErrDuplicateName = errors.New("已存在同名实例")

// ErrInstanceNotFound 表示按 ID 找不到未删除的实例。
var ErrInstanceNotFound = errors.New("实例不存在")

// schemaStatements 是 servers 表的建表语句。
//
// 除用户指定的列外，额外保留创建向导里的核心类型与堆内存：
// core_type、memory_min_mb、memory_max_mb。JVM 预设不落库，
// 只把额外参数写进 java_args。
var schemaStatements = []string{
	`CREATE TABLE IF NOT EXISTS servers (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		public_id     TEXT    NOT NULL UNIQUE,
		name          TEXT    NOT NULL,
		status        TEXT    NOT NULL DEFAULT 'installing'
		              CHECK (status IN ('installing','stopped','starting','running','stopping','crashed','deleting')),
		edition       TEXT    CHECK (edition IS NULL OR edition = 'java'),
		version       TEXT    NOT NULL DEFAULT '',
		jar_path      TEXT    NOT NULL DEFAULT '',
		java_bin      TEXT    NOT NULL DEFAULT '',
		java_args     TEXT    NOT NULL DEFAULT '',
		game_port     INTEGER NOT NULL DEFAULT 25565,
		rcon_port     INTEGER,
		instance_dir  TEXT    NOT NULL,
		auto_start    INTEGER NOT NULL DEFAULT 0 CHECK (auto_start IN (0,1)),
		created_at    TEXT    NOT NULL,
		updated_at    TEXT    NOT NULL,
		deleted_at    TEXT,
		core_type     TEXT    NOT NULL DEFAULT '',
		memory_min_mb INTEGER NOT NULL DEFAULT 512,
		memory_max_mb INTEGER NOT NULL DEFAULT 1024
	)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_servers_name
		ON servers(name COLLATE NOCASE) WHERE deleted_at IS NULL`,
}

// Store 是 panel.sqlite 的实例存储。
// 打开时自动建表；单个面板进程是唯一写者，连接数限制为 1 以避免 SQLite 写锁竞争。
type Store struct {
	path string

	once sync.Once
	db   *sql.DB
	err  error
}

// DefaultStorePath 返回默认的数据库路径：CrysnalData/Configs/panel.sqlite。
func DefaultStorePath() string {
	return filepath.Join(storage.ConfigsDir(), DBFile)
}

// NewStore 创建存储，path 为空时使用 DefaultStorePath()。
// 数据库文件与表在首次访问时创建。
func NewStore(path string) *Store {
	if path == "" {
		path = DefaultStorePath()
	}
	return &Store{path: path}
}

// Path 返回数据库文件路径，便于接口回显与测试。
func (s *Store) Path() string { return s.path }

// Close 关闭底层数据库连接。
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// open 惰性打开数据库并保证 servers 表存在。
func (s *Store) open() (*sql.DB, error) {
	s.once.Do(func() {
		if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
			s.err = fmt.Errorf("创建配置目录: %w", err)
			return
		}
		db, err := sql.Open("sqlite", s.path)
		if err != nil {
			s.err = fmt.Errorf("打开实例数据库: %w", err)
			return
		}
		// SQLite 只允许一个写者；单连接同时避免 database is locked。
		db.SetMaxOpenConns(1)
		if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
			_ = db.Close()
			s.err = fmt.Errorf("设置 SQLite busy_timeout: %w", err)
			return
		}
		if _, err := db.Exec(`PRAGMA journal_mode = WAL`); err != nil {
			_ = db.Close()
			s.err = fmt.Errorf("启用 SQLite WAL: %w", err)
			return
		}
		for _, stmt := range schemaStatements {
			if _, err := db.Exec(stmt); err != nil {
				_ = db.Close()
				s.err = fmt.Errorf("初始化实例数据库: %w", err)
				return
			}
		}
		// 老库的建表语句不会补列，按需 ALTER 追加上新增列。
		if err := ensureColumn(db, "servers", "rcon_port",
			`ALTER TABLE servers ADD COLUMN rcon_port INTEGER`); err != nil {
			_ = db.Close()
			s.err = fmt.Errorf("升级实例数据库: %w", err)
			return
		}
		s.db = db
	})
	return s.db, s.err
}

// List 返回全部未删除实例，按自增 ID 排序。
func (s *Store) List(ctx context.Context) ([]Instance, error) {
	db, err := s.open()
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, public_id, name, status, edition, version, jar_path, java_bin,
		       java_args, game_port, rcon_port, instance_dir, auto_start, created_at,
		       updated_at, deleted_at, core_type, memory_min_mb, memory_max_mb
		FROM servers
		WHERE deleted_at IS NULL
		ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("查询实例列表: %w", err)
	}
	defer rows.Close()

	items := make([]Instance, 0)
	for rows.Next() {
		item, err := scanInstance(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("读取实例列表: %w", err)
	}
	return items, nil
}

// HasName 报告是否已有同名（大小写不敏感）的未删除实例。
// 创建流程在下载核心/Java 之前先用它挡掉重名，避免白下载几百 MB 才拿到 409。
func (s *Store) HasName(ctx context.Context, name string) (bool, error) {
	db, err := s.open()
	if err != nil {
		return false, err
	}
	var exists int
	err = db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM servers WHERE name = ? COLLATE NOCASE AND deleted_at IS NULL)`,
		name).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("检查实例名: %w", err)
	}
	return exists == 1, nil
}

// Create 插入一行实例。ID 由 SQLite 自增分配；PublicID 为空时自动生成。
// 同名实例返回 ErrDuplicateName。
func (s *Store) Create(ctx context.Context, inst *Instance) error {
	db, err := s.open()
	if err != nil {
		return err
	}
	if inst.PublicID == "" {
		inst.PublicID = newPublicID()
	}
	if inst.Status == "" {
		inst.Status = StatusInstalling
	}
	if !inst.Status.Valid() {
		return fmt.Errorf("未知的实例状态 %q", inst.Status)
	}
	if inst.RconPort < 0 {
		return fmt.Errorf("RCON 端口不能为负数：%d", inst.RconPort)
	}
	now := time.Now().UTC()
	if inst.CreatedAt.IsZero() {
		inst.CreatedAt = now
	}
	inst.UpdatedAt = now

	var edition any
	if inst.Edition != nil {
		edition = *inst.Edition
	}
	// RCON 是可选功能：0 表示未启用，落库为 NULL。
	var rconPort any
	if inst.RconPort > 0 {
		rconPort = inst.RconPort
	}
	res, err := db.ExecContext(ctx, `
		INSERT INTO servers (
			public_id, name, status, edition, version, jar_path, java_bin, java_args,
			game_port, rcon_port, instance_dir, auto_start, created_at, updated_at,
			core_type, memory_min_mb, memory_max_mb
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		inst.PublicID, inst.Name, string(inst.Status), edition, inst.Version,
		inst.JarPath, inst.JavaBin, inst.JavaArgs, inst.GamePort, rconPort,
		inst.InstanceDir, boolToInt(inst.AutoStart), formatTime(inst.CreatedAt),
		formatTime(inst.UpdatedAt), inst.CoreType, inst.MemoryMinMb, inst.MemoryMaxMb)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed: servers.name") {
			return ErrDuplicateName
		}
		return fmt.Errorf("写入实例记录: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("读取实例 ID: %w", err)
	}
	inst.ID = int(id)
	return nil
}

// UpdateStatus 修改实例状态并刷新 updated_at。
func (s *Store) UpdateStatus(ctx context.Context, id int, status Status) error {
	if !status.Valid() {
		return fmt.Errorf("未知的实例状态 %q", status)
	}
	db, err := s.open()
	if err != nil {
		return err
	}
	res, err := db.ExecContext(ctx,
		`UPDATE servers SET status = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		string(status), formatTime(time.Now().UTC()), id)
	if err != nil {
		return fmt.Errorf("更新实例状态: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("读取更新行数: %w", err)
	}
	if affected == 0 {
		return ErrInstanceNotFound
	}
	return nil
}

// Delete 硬删除一行实例，用于创建失败时清理占位记录。
func (s *Store) Delete(ctx context.Context, id int) error {
	db, err := s.open()
	if err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM servers WHERE id = ?`, id); err != nil {
		return fmt.Errorf("删除实例记录: %w", err)
	}
	return nil
}

// scanner 由 *sql.Row 与 *sql.Rows 共同满足。
type scanner interface {
	Scan(dest ...any) error
}

func scanInstance(row scanner) (Instance, error) {
	var (
		item                 Instance
		status               string
		edition              sql.NullString
		rconPort             sql.NullInt64
		autoStart            int
		createdAt, updatedAt string
		deletedAt            sql.NullString
	)
	if err := row.Scan(
		&item.ID, &item.PublicID, &item.Name, &status, &edition, &item.Version,
		&item.JarPath, &item.JavaBin, &item.JavaArgs, &item.GamePort, &rconPort,
		&item.InstanceDir, &autoStart, &createdAt, &updatedAt, &deletedAt,
		&item.CoreType, &item.MemoryMinMb, &item.MemoryMaxMb,
	); err != nil {
		return Instance{}, fmt.Errorf("读取实例记录: %w", err)
	}
	item.Status = Status(status)
	item.AutoStart = autoStart != 0
	if rconPort.Valid {
		item.RconPort = int(rconPort.Int64)
	}
	if edition.Valid {
		value := edition.String
		item.Edition = &value
	}
	created, err := parseTime(createdAt)
	if err != nil {
		return Instance{}, fmt.Errorf("解析实例创建时间: %w", err)
	}
	updated, err := parseTime(updatedAt)
	if err != nil {
		return Instance{}, fmt.Errorf("解析实例更新时间: %w", err)
	}
	item.CreatedAt = created
	item.UpdatedAt = updated
	if deletedAt.Valid {
		deleted, err := parseTime(deletedAt.String)
		if err != nil {
			return Instance{}, fmt.Errorf("解析实例删除时间: %w", err)
		}
		item.DeletedAt = &deleted
	}
	return item, nil
}

// ensureColumn 在表缺少指定列时执行 ddl，用于给老库补上新增列。
func ensureColumn(db *sql.DB, table, column, ddl string) error {
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	_, err = db.Exec(ddl)
	return err
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(value string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, value)
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
