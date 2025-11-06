package storageutil

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LocalStorage 本地文件存储
type LocalStorage struct {
	basePath string
}

// NewLocalStorage 创建本地存储
func NewLocalStorage(basePath string) (*LocalStorage, error) {
	// 确保基础路径存在
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create base path: %v", err)
	}
	
	return &LocalStorage{
		basePath: basePath,
	}, nil
}

// getFullPath 获取完整路径
func (ls *LocalStorage) getFullPath(key string) string {
	return filepath.Join(ls.basePath, filepath.FromSlash(key))
}

// Put 存储对象
func (ls *LocalStorage) Put(key string, data []byte) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	fullPath := ls.getFullPath(key)
	
	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}
	
	return ioutil.WriteFile(fullPath, data, 0644)
}

// PutReader 从Reader存储对象
func (ls *LocalStorage) PutReader(key string, reader io.Reader) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	fullPath := ls.getFullPath(key)
	
	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}
	
	file, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()
	
	_, err = io.Copy(file, reader)
	return err
}

// Get 获取对象
func (ls *LocalStorage) Get(key string) ([]byte, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	fullPath := ls.getFullPath(key)
	return ioutil.ReadFile(fullPath)
}

// GetReader 获取对象Reader
func (ls *LocalStorage) GetReader(key string) (io.ReadCloser, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	fullPath := ls.getFullPath(key)
	return os.Open(fullPath)
}

// Delete 删除对象
func (ls *LocalStorage) Delete(key string) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	fullPath := ls.getFullPath(key)
	return os.Remove(fullPath)
}

// Exists 检查对象是否存在
func (ls *LocalStorage) Exists(key string) (bool, error) {
	if err := ValidateKey(key); err != nil {
		return false, err
	}
	
	fullPath := ls.getFullPath(key)
	_, err := os.Stat(fullPath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// List 列出对象
func (ls *LocalStorage) List(prefix string) ([]string, error) {
	var keys []string
	
	searchPath := ls.basePath
	if prefix != "" {
		searchPath = ls.getFullPath(prefix)
	}
	
	err := filepath.Walk(searchPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() {
			// 转换为相对路径
			relPath, err := filepath.Rel(ls.basePath, path)
			if err != nil {
				return err
			}
			
			// 转换为统一的斜杠格式
			key := filepath.ToSlash(relPath)
			
			// 检查前缀匹配
			if prefix == "" || strings.HasPrefix(key, prefix) {
				keys = append(keys, key)
			}
		}
		
		return nil
	})
	
	return keys, err
}

// Copy 复制对象
func (ls *LocalStorage) Copy(srcKey, dstKey string) error {
	if err := ValidateKey(srcKey); err != nil {
		return err
	}
	if err := ValidateKey(dstKey); err != nil {
		return err
	}
	
	srcPath := ls.getFullPath(srcKey)
	dstPath := ls.getFullPath(dstKey)
	
	// 确保目标目录存在
	dir := filepath.Dir(dstPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}
	
	// 复制文件
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer srcFile.Close()
	
	dstFile, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer dstFile.Close()
	
	_, err = io.Copy(dstFile, srcFile)
	return err
}

// Move 移动对象
func (ls *LocalStorage) Move(srcKey, dstKey string) error {
	if err := ls.Copy(srcKey, dstKey); err != nil {
		return err
	}
	return ls.Delete(srcKey)
}

// GetURL 获取访问URL（本地存储返回文件路径）
func (ls *LocalStorage) GetURL(key string, expires time.Duration) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	
	exists, err := ls.Exists(key)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", fmt.Errorf("object not found: %s", key)
	}
	
	fullPath := ls.getFullPath(key)
	return "file://" + fullPath, nil
}

// Size 获取对象大小
func (ls *LocalStorage) Size(key string) (int64, error) {
	if err := ValidateKey(key); err != nil {
		return 0, err
	}
	
	fullPath := ls.getFullPath(key)
	info, err := os.Stat(fullPath)
	if err != nil {
		return 0, err
	}
	
	return info.Size(), nil
}

// Close 关闭存储连接（本地存储无需关闭）
func (ls *LocalStorage) Close() error {
	return nil
}

// MemoryStorage 内存存储
type MemoryStorage struct {
	data map[string][]byte
}

// NewMemoryStorage 创建内存存储
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string][]byte),
	}
}

// Put 存储对象
func (ms *MemoryStorage) Put(key string, data []byte) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	// 复制数据以避免外部修改
	copied := make([]byte, len(data))
	copy(copied, data)
	ms.data[key] = copied
	
	return nil
}

// PutReader 从Reader存储对象
func (ms *MemoryStorage) PutReader(key string, reader io.Reader) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	data, err := ioutil.ReadAll(reader)
	if err != nil {
		return err
	}
	
	return ms.Put(key, data)
}

// Get 获取对象
func (ms *MemoryStorage) Get(key string) ([]byte, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	data, exists := ms.data[key]
	if !exists {
		return nil, fmt.Errorf("object not found: %s", key)
	}
	
	// 复制数据以避免外部修改
	copied := make([]byte, len(data))
	copy(copied, data)
	
	return copied, nil
}

// GetReader 获取对象Reader
func (ms *MemoryStorage) GetReader(key string) (io.ReadCloser, error) {
	data, err := ms.Get(key)
	if err != nil {
		return nil, err
	}
	
	return ioutil.NopCloser(strings.NewReader(string(data))), nil
}

// Delete 删除对象
func (ms *MemoryStorage) Delete(key string) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	delete(ms.data, key)
	return nil
}

// Exists 检查对象是否存在
func (ms *MemoryStorage) Exists(key string) (bool, error) {
	if err := ValidateKey(key); err != nil {
		return false, err
	}
	
	_, exists := ms.data[key]
	return exists, nil
}

// List 列出对象
func (ms *MemoryStorage) List(prefix string) ([]string, error) {
	var keys []string
	
	for key := range ms.data {
		if prefix == "" || strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	
	return keys, nil
}

// Copy 复制对象
func (ms *MemoryStorage) Copy(srcKey, dstKey string) error {
	data, err := ms.Get(srcKey)
	if err != nil {
		return err
	}
	
	return ms.Put(dstKey, data)
}

// Move 移动对象
func (ms *MemoryStorage) Move(srcKey, dstKey string) error {
	if err := ms.Copy(srcKey, dstKey); err != nil {
		return err
	}
	return ms.Delete(srcKey)
}

// GetURL 获取访问URL（内存存储不支持URL访问）
func (ms *MemoryStorage) GetURL(key string, expires time.Duration) (string, error) {
	return "", fmt.Errorf("memory storage does not support URL access")
}

// Size 获取对象大小
func (ms *MemoryStorage) Size(key string) (int64, error) {
	data, err := ms.Get(key)
	if err != nil {
		return 0, err
	}
	
	return int64(len(data)), nil
}

// Close 关闭存储连接
func (ms *MemoryStorage) Close() error {
	ms.data = make(map[string][]byte)
	return nil
}

// Clear 清空所有数据
func (ms *MemoryStorage) Clear() {
	ms.data = make(map[string][]byte)
}

// Count 获取对象数量
func (ms *MemoryStorage) Count() int {
	return len(ms.data)
}