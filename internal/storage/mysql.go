package storage

import (
	"database/sql"
	"fmt"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gpencil/short_url/internal/service"
)

// MySQLStorage MySQL 存储实现
type MySQLStorage struct {
	db *sql.DB
}

// MySQLConfig MySQL 配置
type MySQLConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

func NewMySQLStorage(config MySQLConfig) (*MySQLStorage, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Database,
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// 设置连接池参数 最大 100 个连接，空闲 10 个
	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(10)

	storage := &MySQLStorage{db: db}

	return storage, nil
}

// Save 保存短链接映射关系
// 如果短码已存在，返回错误
func (m *MySQLStorage) Save(shortCode, longURL string) error {
	query := `INSERT INTO short_urls (short_code, long_url) VALUES (?, ?)`

	_, err := m.db.Exec(query, shortCode, longURL)
	if err != nil {
		// 检查是否是唯一约束冲突
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "duplicate key") {
			return fmt.Errorf("duplicate entry:short code already exists: %w", err)
		}
		return fmt.Errorf("failed to save short URL: %w", err)
	}

	return nil
}

// Get 根据短码获取长链接
func (m *MySQLStorage) Get(shortCode string) (string, error) {
	query := `SELECT long_url FROM short_urls WHERE short_code = ?`

	var longURL string
	err := m.db.QueryRow(query, shortCode).Scan(&longURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", service.ErrNotFound
		}
		return "", fmt.Errorf("failed to get long URL: %w", err)
	}

	return longURL, nil
}

// Exists 检查短码是否存在
func (m *MySQLStorage) Exists(shortCode string) bool {
	query := `SELECT COUNT(*) FROM short_urls WHERE short_code = ?`

	var count int
	err := m.db.QueryRow(query, shortCode).Scan(&count)
	if err != nil {
		return false
	}

	return count > 0
}

// Close 关闭数据库连接
func (m *MySQLStorage) Close() error {
	return m.db.Close()
}

// Delete 删除短链接
func (m *MySQLStorage) Delete(shortCode string) error {
	query := `DELETE FROM short_urls WHERE short_code = ?`
	result, err := m.db.Exec(query, shortCode)
	if err != nil {
		return fmt.Errorf("failed to delete short URL: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rows == 0 {
		return service.ErrNotFound
	}

	return nil
}
