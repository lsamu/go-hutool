package storageutil

import (
	"fmt"
	"strings"
)

// StorageType 存储类型
type StorageType string

const (
	StorageTypeLocal      StorageType = "local"
	StorageTypeMemory     StorageType = "memory"
	StorageTypeJSON       StorageType = "json"
	StorageTypeAliOSS     StorageType = "alioss"
	StorageTypeTencentCOS StorageType = "tencentcos"
	StorageTypeQiniuKodo  StorageType = "qiniu"
	StorageTypeS3         StorageType = "s3"
	StorageTypeMinIO      StorageType = "minio"
)

// StorageFactory 存储工厂
type StorageFactory struct {
	creators map[StorageType]StorageCreator
}

// StorageCreator 存储创建器
type StorageCreator func(config *StorageConfig) (Storage, error)

// NewStorageFactory 创建存储工厂
func NewStorageFactory() *StorageFactory {
	factory := &StorageFactory{
		creators: make(map[StorageType]StorageCreator),
	}
	
	// 注册默认存储类型
	factory.Register(StorageTypeLocal, createLocalStorage)
	factory.Register(StorageTypeMemory, createMemoryStorage)
	factory.Register(StorageTypeJSON, createJSONStorage)
	factory.Register(StorageTypeAliOSS, createAliOSSStorage)
	factory.Register(StorageTypeTencentCOS, createTencentCOSStorage)
	factory.Register(StorageTypeQiniuKodo, createQiniuKodoStorage)
	factory.Register(StorageTypeMinIO, createMinIOStorage)
	
	return factory
}

// Register 注册存储创建器
func (sf *StorageFactory) Register(storageType StorageType, creator StorageCreator) {
	sf.creators[storageType] = creator
}

// Create 创建存储实例
func (sf *StorageFactory) Create(config *StorageConfig) (Storage, error) {
	if config == nil {
		return nil, fmt.Errorf("storage config is nil")
	}
	
	storageType := StorageType(strings.ToLower(config.Type))
	creator, exists := sf.creators[storageType]
	if !exists {
		return nil, fmt.Errorf("unsupported storage type: %s", config.Type)
	}
	
	return creator(config)
}

// GetSupportedTypes 获取支持的存储类型
func (sf *StorageFactory) GetSupportedTypes() []StorageType {
	types := make([]StorageType, 0, len(sf.creators))
	for storageType := range sf.creators {
		types = append(types, storageType)
	}
	return types
}

// 默认存储创建器

// createLocalStorage 创建本地存储
func createLocalStorage(config *StorageConfig) (Storage, error) {
	basePath := config.Endpoint
	if basePath == "" {
		basePath = "./storage"
	}
	
	return NewLocalStorage(basePath)
}

// createMemoryStorage 创建内存存储
func createMemoryStorage(config *StorageConfig) (Storage, error) {
	return NewMemoryStorage(), nil
}

// createJSONStorage 创建JSON存储
func createJSONStorage(config *StorageConfig) (Storage, error) {
	filename := config.Endpoint
	if filename == "" {
		filename = "storage.json"
	}
	
	return NewJSONStorage(filename)
}

// createAliOSSStorage 创建阿里云OSS存储
func createAliOSSStorage(config *StorageConfig) (Storage, error) {
	if config.Endpoint == "" {
		return nil, fmt.Errorf("endpoint is required for AliOSS")
	}
	if config.Bucket == "" {
		return nil, fmt.Errorf("bucket is required for AliOSS")
	}
	if config.AccessKey == "" {
		return nil, fmt.Errorf("accessKey is required for AliOSS")
	}
	if config.SecretKey == "" {
		return nil, fmt.Errorf("secretKey is required for AliOSS")
	}
	
	return NewAliOSSStorage(config.Endpoint, config.Bucket, config.AccessKey, config.SecretKey), nil
}

// createTencentCOSStorage 创建腾讯云COS存储
func createTencentCOSStorage(config *StorageConfig) (Storage, error) {
	if config.Endpoint == "" {
		return nil, fmt.Errorf("endpoint is required for TencentCOS")
	}
	if config.Bucket == "" {
		return nil, fmt.Errorf("bucket is required for TencentCOS")
	}
	if config.AccessKey == "" {
		return nil, fmt.Errorf("accessKey is required for TencentCOS")
	}
	if config.SecretKey == "" {
		return nil, fmt.Errorf("secretKey is required for TencentCOS")
	}
	if config.Region == "" {
		return nil, fmt.Errorf("region is required for TencentCOS")
	}
	
	return NewTencentCOSStorage(config.Endpoint, config.Bucket, config.Region, config.AccessKey, config.SecretKey), nil
}

// createQiniuKodoStorage 创建七牛云Kodo存储
func createQiniuKodoStorage(config *StorageConfig) (Storage, error) {
	if config.Endpoint == "" {
		return nil, fmt.Errorf("endpoint is required for QiniuKodo")
	}
	if config.Bucket == "" {
		return nil, fmt.Errorf("bucket is required for QiniuKodo")
	}
	if config.AccessKey == "" {
		return nil, fmt.Errorf("accessKey is required for QiniuKodo")
	}
	if config.SecretKey == "" {
		return nil, fmt.Errorf("secretKey is required for QiniuKodo")
	}
	
	// 从Options中获取域名
	domain := config.Options["domain"]
	if domain == "" {
		return nil, fmt.Errorf("domain is required for QiniuKodo")
	}
	
	return NewQiniuKodoStorage(config.Endpoint, config.Bucket, config.AccessKey, config.SecretKey, domain), nil
}

// createMinIOStorage 创建MinIO存储
func createMinIOStorage(config *StorageConfig) (Storage, error) {
	if config.Endpoint == "" {
		return nil, fmt.Errorf("endpoint is required for MinIO")
	}
	if config.Bucket == "" {
		return nil, fmt.Errorf("bucket is required for MinIO")
	}
	if config.AccessKey == "" {
		return nil, fmt.Errorf("accessKey is required for MinIO")
	}
	if config.SecretKey == "" {
		return nil, fmt.Errorf("secretKey is required for MinIO")
	}
	
	region := config.Region
	if region == "" {
		region = "us-east-1" // 默认区域
	}
	
	// 从Options中获取是否使用HTTPS
	secure := false
	if config.Options["secure"] == "true" {
		secure = true
	}
	
	return NewMinIOStorage(config.Endpoint, config.Bucket, config.AccessKey, config.SecretKey, region, secure), nil
}

// 全局工厂实例
var defaultFactory = NewStorageFactory()

// CreateStorage 使用默认工厂创建存储
func CreateStorage(config *StorageConfig) (Storage, error) {
	return defaultFactory.Create(config)
}

// RegisterStorageType 注册存储类型到默认工厂
func RegisterStorageType(storageType StorageType, creator StorageCreator) {
	defaultFactory.Register(storageType, creator)
}

// GetSupportedStorageTypes 获取默认工厂支持的存储类型
func GetSupportedStorageTypes() []StorageType {
	return defaultFactory.GetSupportedTypes()
}

// 便捷创建函数

// NewLocalStorageFromPath 从路径创建本地存储
func NewLocalStorageFromPath(path string) (Storage, error) {
	config := &StorageConfig{
		Type:     string(StorageTypeLocal),
		Endpoint: path,
	}
	return CreateStorage(config)
}

// NewMemoryStorageInstance 创建内存存储实例
func NewMemoryStorageInstance() Storage {
	return NewMemoryStorage()
}

// NewJSONStorageFromFile 从文件创建JSON存储
func NewJSONStorageFromFile(filename string) (Storage, error) {
	config := &StorageConfig{
		Type:     string(StorageTypeJSON),
		Endpoint: filename,
	}
	return CreateStorage(config)
}

// NewAliOSSStorageFromConfig 从配置创建阿里云OSS存储
func NewAliOSSStorageFromConfig(endpoint, bucket, accessKey, secretKey string) (Storage, error) {
	config := &StorageConfig{
		Type:      string(StorageTypeAliOSS),
		Endpoint:  endpoint,
		Bucket:    bucket,
		AccessKey: accessKey,
		SecretKey: secretKey,
	}
	return CreateStorage(config)
}

// StorageBuilder 存储构建器
type StorageBuilder struct {
	config *StorageConfig
}

// NewStorageBuilder 创建存储构建器
func NewStorageBuilder() *StorageBuilder {
	return &StorageBuilder{
		config: &StorageConfig{
			Options: make(map[string]string),
		},
	}
}

// Type 设置存储类型
func (sb *StorageBuilder) Type(storageType StorageType) *StorageBuilder {
	sb.config.Type = string(storageType)
	return sb
}

// Endpoint 设置端点
func (sb *StorageBuilder) Endpoint(endpoint string) *StorageBuilder {
	sb.config.Endpoint = endpoint
	return sb
}

// Bucket 设置存储桶
func (sb *StorageBuilder) Bucket(bucket string) *StorageBuilder {
	sb.config.Bucket = bucket
	return sb
}

// AccessKey 设置访问密钥
func (sb *StorageBuilder) AccessKey(accessKey string) *StorageBuilder {
	sb.config.AccessKey = accessKey
	return sb
}

// SecretKey 设置密钥
func (sb *StorageBuilder) SecretKey(secretKey string) *StorageBuilder {
	sb.config.SecretKey = secretKey
	return sb
}

// Region 设置区域
func (sb *StorageBuilder) Region(region string) *StorageBuilder {
	sb.config.Region = region
	return sb
}

// Option 设置选项
func (sb *StorageBuilder) Option(key, value string) *StorageBuilder {
	sb.config.Options[key] = value
	return sb
}

// Build 构建存储实例
func (sb *StorageBuilder) Build() (Storage, error) {
	return CreateStorage(sb.config)
}

// GetConfig 获取配置
func (sb *StorageBuilder) GetConfig() *StorageConfig {
	return sb.config
}