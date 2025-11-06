package setting

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config 配置结构
type Config struct {
	data map[string]interface{}
	mu   sync.RWMutex
	file string // 配置文件路径
}

// New 创建新的配置实例
func New() *Config {
	return &Config{
		data: make(map[string]interface{}),
	}
}

// LoadYAMLString 从YAML字符串加载配置
func LoadYAMLString(s string) (*Config, error) {
	m := make(map[string]interface{})
	err := yaml.Unmarshal([]byte(s), &m)
	if err != nil {
		return nil, err
	}
	return &Config{data: m}, nil
}

// LoadYAMLFile 从YAML文件加载配置
func LoadYAMLFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	
	config, err := LoadYAMLString(string(data))
	if err != nil {
		return nil, err
	}
	
	config.file = filename
	return config, nil
}

// LoadJSONFile 从JSON文件加载配置
func LoadJSONFile(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	
	m := make(map[string]interface{})
	err = json.Unmarshal(data, &m)
	if err != nil {
		return nil, err
	}
	
	return &Config{
		data: m,
		file: filename,
	}, nil
}

// LoadPropertiesFile 从Properties文件加载配置
func LoadPropertiesFile(filename string) (*Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	
	config := &Config{
		data: make(map[string]interface{}),
		file: filename,
	}
	
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		
		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		
		// 查找等号分隔符
		if idx := strings.Index(line, "="); idx != -1 {
			key := strings.TrimSpace(line[:idx])
			value := strings.TrimSpace(line[idx+1:])
			
			// 尝试转换为合适的类型
			config.data[key] = parseValue(value)
		}
	}
	
	return config, scanner.Err()
}

// parseValue 解析值为合适的类型
func parseValue(value string) interface{} {
	// 尝试解析为布尔值
	if value == "true" {
		return true
	}
	if value == "false" {
		return false
	}
	
	// 尝试解析为整数
	if intVal, err := strconv.Atoi(value); err == nil {
		return intVal
	}
	
	// 尝试解析为浮点数
	if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
		return floatVal
	}
	
	// 默认为字符串
	return value
}

// Get 获取配置值，支持点号分隔的路径
func (c *Config) Get(key string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	return c.getValue(c.data, key)
}

// getValue 递归获取嵌套值
func (c *Config) getValue(data interface{}, key string) interface{} {
	if key == "" {
		return data
	}
	
	parts := strings.SplitN(key, ".", 2)
	currentKey := parts[0]
	
	switch v := data.(type) {
	case map[string]interface{}:
		if value, exists := v[currentKey]; exists {
			if len(parts) == 1 {
				return value
			}
			return c.getValue(value, parts[1])
		}
	case map[interface{}]interface{}:
		if value, exists := v[currentKey]; exists {
			if len(parts) == 1 {
				return value
			}
			return c.getValue(value, parts[1])
		}
	}
	
	return nil
}

// Set 设置配置值
func (c *Config) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.setValue(c.data, key, value)
}

// setValue 递归设置嵌套值
func (c *Config) setValue(data map[string]interface{}, key string, value interface{}) {
	parts := strings.SplitN(key, ".", 2)
	currentKey := parts[0]
	
	if len(parts) == 1 {
		data[currentKey] = value
		return
	}
	
	// 确保中间路径存在
	if _, exists := data[currentKey]; !exists {
		data[currentKey] = make(map[string]interface{})
	}
	
	if nextMap, ok := data[currentKey].(map[string]interface{}); ok {
		c.setValue(nextMap, parts[1], value)
	} else {
		// 如果不是map，创建新的map
		newMap := make(map[string]interface{})
		c.setValue(newMap, parts[1], value)
		data[currentKey] = newMap
	}
}

// GetString 获取字符串值
func (c *Config) GetString(key string) string {
	if value := c.Get(key); value != nil {
		if str, ok := value.(string); ok {
			return str
		}
		return fmt.Sprintf("%v", value)
	}
	return ""
}

// GetInt 获取整数值
func (c *Config) GetInt(key string) int {
	if value := c.Get(key); value != nil {
		switch v := value.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		case string:
			if i, err := strconv.Atoi(v); err == nil {
				return i
			}
		}
	}
	return 0
}

// GetFloat64 获取浮点数值
func (c *Config) GetFloat64(key string) float64 {
	if value := c.Get(key); value != nil {
		switch v := value.(type) {
		case float64:
			return v
		case int:
			return float64(v)
		case int64:
			return float64(v)
		case string:
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return f
			}
		}
	}
	return 0.0
}

// GetBool 获取布尔值
func (c *Config) GetBool(key string) bool {
	if value := c.Get(key); value != nil {
		switch v := value.(type) {
		case bool:
			return v
		case string:
			return v == "true" || v == "1" || v == "yes"
		case int:
			return v != 0
		}
	}
	return false
}

// GetStringSlice 获取字符串切片
func (c *Config) GetStringSlice(key string) []string {
	if value := c.Get(key); value != nil {
		if slice, ok := value.([]interface{}); ok {
			result := make([]string, len(slice))
			for i, v := range slice {
				result[i] = fmt.Sprintf("%v", v)
			}
			return result
		}
	}
	return []string{}
}

// Has 检查键是否存在
func (c *Config) Has(key string) bool {
	return c.Get(key) != nil
}

// Delete 删除配置项
func (c *Config) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.deleteValue(c.data, key)
}

// deleteValue 递归删除值
func (c *Config) deleteValue(data map[string]interface{}, key string) {
	parts := strings.SplitN(key, ".", 2)
	currentKey := parts[0]
	
	if len(parts) == 1 {
		delete(data, currentKey)
		return
	}
	
	if nextMap, ok := data[currentKey].(map[string]interface{}); ok {
		c.deleteValue(nextMap, parts[1])
	}
}

// Keys 获取所有顶级键
func (c *Config) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	keys := make([]string, 0, len(c.data))
	for k := range c.data {
		keys = append(keys, k)
	}
	return keys
}

// ToMap 转换为map
func (c *Config) ToMap() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	// 深拷贝
	result := make(map[string]interface{})
	for k, v := range c.data {
		result[k] = v
	}
	return result
}
// Save 保存配置到文件
func (c *Config) Save() error {
	if c.file == "" {
		return fmt.Errorf("没有指定配置文件路径")
	}
	return c.SaveAs(c.file)
}

// SaveAs 保存配置到指定文件
func (c *Config) SaveAs(filename string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	ext := strings.ToLower(filename[strings.LastIndex(filename, ".")+1:])
	
	switch ext {
	case "yaml", "yml":
		return c.saveAsYAML(filename)
	case "json":
		return c.saveAsJSON(filename)
	case "properties":
		return c.saveAsProperties(filename)
	default:
		return fmt.Errorf("不支持的文件格式: %s", ext)
	}
}

// saveAsYAML 保存为YAML格式
func (c *Config) saveAsYAML(filename string) error {
	data, err := yaml.Marshal(c.data)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// saveAsJSON 保存为JSON格式
func (c *Config) saveAsJSON(filename string) error {
	data, err := json.MarshalIndent(c.data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

// saveAsProperties 保存为Properties格式
func (c *Config) saveAsProperties(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	writer := bufio.NewWriter(file)
	defer writer.Flush()
	
	c.writeProperties(writer, "", c.data)
	return nil
}

// writeProperties 递归写入Properties格式
func (c *Config) writeProperties(writer *bufio.Writer, prefix string, data interface{}) {
	switch v := data.(type) {
	case map[string]interface{}:
		for key, value := range v {
			fullKey := key
			if prefix != "" {
				fullKey = prefix + "." + key
			}
			c.writeProperties(writer, fullKey, value)
		}
	case map[interface{}]interface{}:
		for key, value := range v {
			fullKey := fmt.Sprintf("%v", key)
			if prefix != "" {
				fullKey = prefix + "." + fullKey
			}
			c.writeProperties(writer, fullKey, value)
		}
	default:
		writer.WriteString(fmt.Sprintf("%s=%v\n", prefix, v))
	}
}

// Merge 合并另一个配置
func (c *Config) Merge(other *Config) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	other.mu.RLock()
	defer other.mu.RUnlock()
	
	c.mergeMap(c.data, other.data)
}

// mergeMap 递归合并map
func (c *Config) mergeMap(dst, src map[string]interface{}) {
	for key, value := range src {
		if dstValue, exists := dst[key]; exists {
			if dstMap, ok := dstValue.(map[string]interface{}); ok {
				if srcMap, ok := value.(map[string]interface{}); ok {
					c.mergeMap(dstMap, srcMap)
					continue
				}
			}
		}
		dst[key] = value
	}
}

// Clone 克隆配置
func (c *Config) Clone() *Config {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	newConfig := &Config{
		data: make(map[string]interface{}),
		file: c.file,
	}
	
	c.mergeMap(newConfig.data, c.data)
	return newConfig
}

// SetFile 设置配置文件路径
func (c *Config) SetFile(filename string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.file = filename
}

// GetFile 获取配置文件路径
func (c *Config) GetFile() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.file
}

// 全局默认配置实例
var defaultConfig = New()

// 全局便捷函数

// Load 加载配置文件到全局配置
func Load(filename string) error {
	ext := strings.ToLower(filename[strings.LastIndex(filename, ".")+1:])
	
	var config *Config
	var err error
	
	switch ext {
	case "yaml", "yml":
		config, err = LoadYAMLFile(filename)
	case "json":
		config, err = LoadJSONFile(filename)
	case "properties":
		config, err = LoadPropertiesFile(filename)
	default:
		return fmt.Errorf("不支持的文件格式: %s", ext)
	}
	
	if err != nil {
		return err
	}
	
	defaultConfig = config
	return nil
}

// Get 获取全局配置值
func Get(key string) interface{} {
	return defaultConfig.Get(key)
}

// Set 设置全局配置值
func Set(key string, value interface{}) {
	defaultConfig.Set(key, value)
}

// GetString 获取全局字符串配置
func GetString(key string) string {
	return defaultConfig.GetString(key)
}

// GetInt 获取全局整数配置
func GetInt(key string) int {
	return defaultConfig.GetInt(key)
}

// GetFloat64 获取全局浮点数配置
func GetFloat64(key string) float64 {
	return defaultConfig.GetFloat64(key)
}

// GetBool 获取全局布尔配置
func GetBool(key string) bool {
	return defaultConfig.GetBool(key)
}

// GetStringSlice 获取全局字符串切片配置
func GetStringSlice(key string) []string {
	return defaultConfig.GetStringSlice(key)
}

// Has 检查全局配置中键是否存在
func Has(key string) bool {
	return defaultConfig.Has(key)
}

// Save 保存全局配置
func Save() error {
	return defaultConfig.Save()
}

// SaveAs 保存全局配置到指定文件
func SaveAs(filename string) error {
	return defaultConfig.SaveAs(filename)
}