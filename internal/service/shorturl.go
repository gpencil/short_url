package service

import (
	"crypto/md5"
	"encoding/base64"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

var (
	ErrEmptyURL     = errors.New("URL cannot be empty")
	ErrNotFound     = errors.New("short URL not found")
	ErrInvalidShort = errors.New("invalid short URL")
)

// Storage 定义存储接口
type Storage interface {
	// Save 保存短链接映射关系
	Save(shortCode, longURL string) error
	// Get 根据短码获取长链接
	Get(shortCode string) (string, error)
	// Exists 检查短码是否存在
	Exists(shortCode string) bool
}

// ShortURLService 短链接服务
type ShortURLService struct {
	storage Storage
	length  int // 短码长度
}

// NewShortURLService 创建短链接服务
func NewShortURLService(storage Storage, length int) *ShortURLService {
	if length <= 0 {
		length = 6
	}
	return &ShortURLService{
		storage: storage,
		length:  length,
	}
}

// Shorten 将长链接转换为短链接
func (s *ShortURLService) Shorten(longURL string) (string, error) {
	if longURL == "" {
		return "", ErrEmptyURL
	}

	// 最多重试 100 次
	maxRetries := 100
	for attempt := 0; attempt < maxRetries; attempt++ {
		// 生成短码，如果不是第一次尝试，加入随机后缀
		var shortCode string
		if attempt == 0 {
			shortCode = s.generateShortCode(longURL)
		} else {
			// 加入时间戳和随机数来避免冲突
			seed := fmt.Sprintf("%s-%d-%d", longURL, time.Now().UnixNano(), rand.Int())
			shortCode = s.generateShortCode(seed)
		}

		// 检查是否已存在相同的映射
		existingURL, err := s.storage.Get(shortCode)
		if err == nil {
			// 短码已存在
			if existingURL == longURL {
				return shortCode, nil
			}
			// 不同 URL，继续重试
			continue
		}
		if err != ErrNotFound {
			// 其他错误，返回
			return "", err
		}

		// 短码不存在，保存
		err = s.storage.Save(shortCode, longURL)
		if err == nil { // 保存成功
			return shortCode, nil
		}

		if strings.HasPrefix(err.Error(), "duplicate entry") {
			continue
		}
		return shortCode, err
	}

	return "", errors.New("failed to generate unique short code after maximum retries")
}

// Expand 将短链接还原为长链接
func (s *ShortURLService) Expand(shortCode string) (string, error) {
	if shortCode == "" {
		return "", ErrInvalidShort
	}

	return s.storage.Get(shortCode)
}

// generateShortCode 生成短码
func (s *ShortURLService) generateShortCode(url string) string {
	hash := md5.Sum([]byte(url))

	// 转换为 base64 编码
	encoded := base64.URLEncoding.EncodeToString(hash[:])

	// 移除 base64 的填充字符和特殊字符，只保留字母和数字
	result := ""
	for _, ch := range encoded {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
			result += string(ch)
			if len(result) >= s.length {
				break
			}
		}
	}

	// 如果长度不够，补充字符
	if len(result) < s.length {
		// 使用 URL 的其他部分补充
		for i := 0; i < len(url) && len(result) < s.length; i++ {
			ch := url[i]
			if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') {
				result += string(ch)
			}
		}
	}

	// 确保至少有指定长度
	for len(result) < s.length {
		result += "a"
	}

	return result[:s.length]
}
