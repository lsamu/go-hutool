package storageutil

import (
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Storage 存储接口
type Storage interface {
	// Put 存储对象
	Put(key string, data []byte) error
	// PutReader 从Reader存储对象
	PutReader(key string, reader io.Reader) error
	// Get 获取对象
	Get(key string) ([]byte, error)
	// GetReader 获取对象Reader
	GetReader(key string) (io.ReadCloser, error)
	// Delete 删除对象
	Delete(key string) error
	// Exists 检查对象是否存在
	Exists(key string) (bool, error)
	// List 列出对象
	List(prefix string) ([]string, error)
	// Copy 复制对象
	Copy(srcKey, dstKey string) error
	// Move 移动对象
	Move(srcKey, dstKey string) error
	// GetURL 获取访问URL
	GetURL(key string, expires time.Duration) (string, error)
	// Size 获取对象大小
	Size(key string) (int64, error)
	// Close 关闭存储连接
	Close() error
}

// StorageConfig 存储配置
type StorageConfig struct {
	Type      string            `json:"type"`      // 存储类型
	Endpoint  string            `json:"endpoint"`  // 端点
	AccessKey string            `json:"accessKey"` // 访问密钥
	SecretKey string            `json:"secretKey"` // 密钥
	Bucket    string            `json:"bucket"`    // 存储桶
	Region    string            `json:"region"`    // 区域
	Options   map[string]string `json:"options"`   // 其他选项
}

// ObjectInfo 对象信息
type ObjectInfo struct {
	Key          string    `json:"key"`          // 对象键
	Size         int64     `json:"size"`         // 大小
	LastModified time.Time `json:"lastModified"` // 最后修改时间
	ETag         string    `json:"etag"`         // ETag
	ContentType  string    `json:"contentType"`  // 内容类型
}

// StorageManager 存储管理器
type StorageManager struct {
	storages map[string]Storage
}

// NewStorageManager 创建存储管理器
func NewStorageManager() *StorageManager {
	return &StorageManager{
		storages: make(map[string]Storage),
	}
}

// Register 注册存储
func (sm *StorageManager) Register(name string, storage Storage) {
	sm.storages[name] = storage
}

// Get 获取存储
func (sm *StorageManager) Get(name string) (Storage, bool) {
	storage, exists := sm.storages[name]
	return storage, exists
}

// List 列出所有存储
func (sm *StorageManager) List() []string {
	names := make([]string, 0, len(sm.storages))
	for name := range sm.storages {
		names = append(names, name)
	}
	return names
}

// Close 关闭所有存储
func (sm *StorageManager) Close() error {
	for _, storage := range sm.storages {
		if err := storage.Close(); err != nil {
			return err
		}
	}
	return nil
}

// 工具函数

// GenerateKey 生成存储键
func GenerateKey(prefix, filename string) string {
	if prefix == "" {
		return filename
	}
	return fmt.Sprintf("%s/%s", strings.TrimSuffix(prefix, "/"), filename)
}

// ValidateKey 验证存储键
func ValidateKey(key string) error {
	if key == "" {
		return fmt.Errorf("key cannot be empty")
	}
	if strings.Contains(key, "..") {
		return fmt.Errorf("key cannot contain '..'")
	}
	if strings.HasPrefix(key, "/") {
		return fmt.Errorf("key cannot start with '/'")
	}
	return nil
}

// FormatSize 格式化文件大小
func FormatSize(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

// GetMimeType 获取MIME类型
func GetMimeType(filename string) string {
	ext := filepath.Ext(filename)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		return "application/octet-stream"
	}
	return mimeType
}

// ParseSize 解析大小字符串
func ParseSize(sizeStr string) (int64, error) {
	sizeStr = strings.TrimSpace(strings.ToUpper(sizeStr))
	if sizeStr == "" {
		return 0, fmt.Errorf("empty size string")
	}

	// 查找数字部分
	var numStr string
	var unit string
	for i, r := range sizeStr {
		if r >= '0' && r <= '9' || r == '.' {
			numStr += string(r)
		} else {
			unit = sizeStr[i:]
			break
		}
	}

	if numStr == "" {
		return 0, fmt.Errorf("invalid size format: %s", sizeStr)
	}

	size, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid size number: %s", numStr)
	}

	// 转换单位
	switch strings.TrimSpace(unit) {
	case "", "B":
		return int64(size), nil
	case "K", "KB":
		return int64(size * 1024), nil
	case "M", "MB":
		return int64(size * 1024 * 1024), nil
	case "G", "GB":
		return int64(size * 1024 * 1024 * 1024), nil
	case "T", "TB":
		return int64(size * 1024 * 1024 * 1024 * 1024), nil
	default:
		return 0, fmt.Errorf("unknown size unit: %s", unit)
	}
}

// IsValidBucketName 验证存储桶名称
func IsValidBucketName(name string) bool {
	if len(name) < 3 || len(name) > 63 {
		return false
	}
	
	// 只能包含小写字母、数字和连字符
	for _, r := range name {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-') {
			return false
		}
	}
	
	// 不能以连字符开头或结尾
	if name[0] == '-' || name[len(name)-1] == '-' {
		return false
	}
	
	return true
}

// BuildPath 构建路径
func BuildPath(parts ...string) string {
	var result []string
	for _, part := range parts {
		if part != "" {
			result = append(result, strings.Trim(part, "/"))
		}
	}
	return strings.Join(result, "/")
}

// SplitPath 分割路径
func SplitPath(path string) (dir, filename string) {
	path = strings.Trim(path, "/")
	lastSlash := strings.LastIndex(path, "/")
	if lastSlash == -1 {
		return "", path
	}
	return path[:lastSlash], path[lastSlash+1:]
}