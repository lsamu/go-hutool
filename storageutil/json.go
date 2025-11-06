package storageutil

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"strings"
	"sync"
	"time"
)

// JSONStorage JSON文件存储
type JSONStorage struct {
	filename string
	data     map[string]interface{}
	mutex    sync.RWMutex
}

// JSONStorageData 存储数据结构
type JSONStorageData struct {
	Objects   map[string]JSONObject `json:"objects"`
	CreatedAt time.Time             `json:"createdAt"`
	UpdatedAt time.Time             `json:"updatedAt"`
}

// JSONObject 存储对象
type JSONObject struct {
	Data      string    `json:"data"`      // Base64编码的数据
	Size      int64     `json:"size"`      // 大小
	CreatedAt time.Time `json:"createdAt"` // 创建时间
	UpdatedAt time.Time `json:"updatedAt"` // 更新时间
}

// NewJSONStorage 创建JSON存储
func NewJSONStorage(filename string) (*JSONStorage, error) {
	js := &JSONStorage{
		filename: filename,
		data:     make(map[string]interface{}),
	}
	
	// 尝试加载现有数据
	if err := js.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to load JSON storage: %v", err)
	}
	
	return js, nil
}

// load 加载数据
func (js *JSONStorage) load() error {
	js.mutex.Lock()
	defer js.mutex.Unlock()
	
	data, err := ioutil.ReadFile(js.filename)
	if err != nil {
		return err
	}
	
	var storageData JSONStorageData
	if err := json.Unmarshal(data, &storageData); err != nil {
		return err
	}
	
	// 转换为内部格式
	for key, obj := range storageData.Objects {
		js.data[key] = obj
	}
	
	return nil
}

// save 保存数据
func (js *JSONStorage) save() error {
	// 转换为存储格式
	objects := make(map[string]JSONObject)
	for key, value := range js.data {
		if obj, ok := value.(JSONObject); ok {
			objects[key] = obj
		}
	}
	
	storageData := JSONStorageData{
		Objects:   objects,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	
	data, err := json.MarshalIndent(storageData, "", "  ")
	if err != nil {
		return err
	}
	
	return ioutil.WriteFile(js.filename, data, 0644)
}

// Put 存储对象
func (js *JSONStorage) Put(key string, data []byte) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	js.mutex.Lock()
	defer js.mutex.Unlock()
	
	// 编码数据
	encoded := encodeBase64(data)
	
	obj := JSONObject{
		Data:      encoded,
		Size:      int64(len(data)),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	
	js.data[key] = obj
	
	return js.save()
}

// PutReader 从Reader存储对象
func (js *JSONStorage) PutReader(key string, reader io.Reader) error {
	data, err := ioutil.ReadAll(reader)
	if err != nil {
		return err
	}
	
	return js.Put(key, data)
}

// Get 获取对象
func (js *JSONStorage) Get(key string) ([]byte, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	js.mutex.RLock()
	defer js.mutex.RUnlock()
	
	value, exists := js.data[key]
	if !exists {
		return nil, fmt.Errorf("object not found: %s", key)
	}
	
	obj, ok := value.(JSONObject)
	if !ok {
		return nil, fmt.Errorf("invalid object type for key: %s", key)
	}
	
	// 解码数据
	return decodeBase64(obj.Data)
}

// GetReader 获取对象Reader
func (js *JSONStorage) GetReader(key string) (io.ReadCloser, error) {
	data, err := js.Get(key)
	if err != nil {
		return nil, err
	}
	
	return ioutil.NopCloser(strings.NewReader(string(data))), nil
}

// Delete 删除对象
func (js *JSONStorage) Delete(key string) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	js.mutex.Lock()
	defer js.mutex.Unlock()
	
	delete(js.data, key)
	
	return js.save()
}

// Exists 检查对象是否存在
func (js *JSONStorage) Exists(key string) (bool, error) {
	if err := ValidateKey(key); err != nil {
		return false, err
	}
	
	js.mutex.RLock()
	defer js.mutex.RUnlock()
	
	_, exists := js.data[key]
	return exists, nil
}

// List 列出对象
func (js *JSONStorage) List(prefix string) ([]string, error) {
	js.mutex.RLock()
	defer js.mutex.RUnlock()
	
	var keys []string
	
	for key := range js.data {
		if prefix == "" || strings.HasPrefix(key, prefix) {
			keys = append(keys, key)
		}
	}
	
	return keys, nil
}

// Copy 复制对象
func (js *JSONStorage) Copy(srcKey, dstKey string) error {
	data, err := js.Get(srcKey)
	if err != nil {
		return err
	}
	
	return js.Put(dstKey, data)
}

// Move 移动对象
func (js *JSONStorage) Move(srcKey, dstKey string) error {
	if err := js.Copy(srcKey, dstKey); err != nil {
		return err
	}
	return js.Delete(srcKey)
}

// GetURL 获取访问URL（JSON存储不支持URL访问）
func (js *JSONStorage) GetURL(key string, expires time.Duration) (string, error) {
	return "", fmt.Errorf("JSON storage does not support URL access")
}

// Size 获取对象大小
func (js *JSONStorage) Size(key string) (int64, error) {
	if err := ValidateKey(key); err != nil {
		return 0, err
	}
	
	js.mutex.RLock()
	defer js.mutex.RUnlock()
	
	value, exists := js.data[key]
	if !exists {
		return 0, fmt.Errorf("object not found: %s", key)
	}
	
	obj, ok := value.(JSONObject)
	if !ok {
		return 0, fmt.Errorf("invalid object type for key: %s", key)
	}
	
	return obj.Size, nil
}

// Close 关闭存储连接
func (js *JSONStorage) Close() error {
	js.mutex.Lock()
	defer js.mutex.Unlock()
	
	return js.save()
}

// Clear 清空所有数据
func (js *JSONStorage) Clear() error {
	js.mutex.Lock()
	defer js.mutex.Unlock()
	
	js.data = make(map[string]interface{})
	
	return js.save()
}

// Count 获取对象数量
func (js *JSONStorage) Count() int {
	js.mutex.RLock()
	defer js.mutex.RUnlock()
	
	return len(js.data)
}

// GetObjectInfo 获取对象信息
func (js *JSONStorage) GetObjectInfo(key string) (*ObjectInfo, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	js.mutex.RLock()
	defer js.mutex.RUnlock()
	
	value, exists := js.data[key]
	if !exists {
		return nil, fmt.Errorf("object not found: %s", key)
	}
	
	obj, ok := value.(JSONObject)
	if !ok {
		return nil, fmt.Errorf("invalid object type for key: %s", key)
	}
	
	return &ObjectInfo{
		Key:          key,
		Size:         obj.Size,
		LastModified: obj.UpdatedAt,
		ContentType:  GetMimeType(key),
	}, nil
}

// ListObjectInfo 列出对象信息
func (js *JSONStorage) ListObjectInfo(prefix string) ([]*ObjectInfo, error) {
	keys, err := js.List(prefix)
	if err != nil {
		return nil, err
	}
	
	var infos []*ObjectInfo
	for _, key := range keys {
		info, err := js.GetObjectInfo(key)
		if err != nil {
			continue
		}
		infos = append(infos, info)
	}
	
	return infos, nil
}

// 辅助函数

// encodeBase64 编码Base64
func encodeBase64(data []byte) string {
	// 简单的Base64编码实现
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	
	var result strings.Builder
	for i := 0; i < len(data); i += 3 {
		b1 := data[i]
		var b2, b3 byte
		
		if i+1 < len(data) {
			b2 = data[i+1]
		}
		if i+2 < len(data) {
			b3 = data[i+2]
		}
		
		result.WriteByte(chars[b1>>2])
		result.WriteByte(chars[((b1&0x03)<<4)|((b2&0xf0)>>4)])
		
		if i+1 < len(data) {
			result.WriteByte(chars[((b2&0x0f)<<2)|((b3&0xc0)>>6)])
		} else {
			result.WriteByte('=')
		}
		
		if i+2 < len(data) {
			result.WriteByte(chars[b3&0x3f])
		} else {
			result.WriteByte('=')
		}
	}
	
	return result.String()
}

// decodeBase64 解码Base64
func decodeBase64(encoded string) ([]byte, error) {
	// 简单的Base64解码实现
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	
	// 创建字符映射
	charMap := make(map[byte]int)
	for i, c := range chars {
		charMap[byte(c)] = i
	}
	
	// 移除填充字符
	encoded = strings.TrimRight(encoded, "=")
	
	var result []byte
	for i := 0; i < len(encoded); i += 4 {
		var values [4]int
		for j := 0; j < 4 && i+j < len(encoded); j++ {
			if val, ok := charMap[encoded[i+j]]; ok {
				values[j] = val
			}
		}
		
		result = append(result, byte((values[0]<<2)|((values[1]&0x30)>>4)))
		if i+2 < len(encoded) {
			result = append(result, byte(((values[1]&0x0f)<<4)|((values[2]&0x3c)>>2)))
		}
		if i+3 < len(encoded) {
			result = append(result, byte(((values[2]&0x03)<<6)|values[3]))
		}
	}
	
	return result, nil
}