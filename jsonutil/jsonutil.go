package jsonutil

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ToJSON 对象转JSON字节数组
func ToJSON(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}

// ToJSONString 对象转JSON字符串
func ToJSONString(v interface{}) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ToJSONIndent 对象转格式化的JSON字符串
func ToJSONIndent(v interface{}, prefix, indent string) (string, error) {
	b, err := json.MarshalIndent(v, prefix, indent)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ToPrettyJSON 对象转美化的JSON字符串
func ToPrettyJSON(v interface{}) (string, error) {
	return ToJSONIndent(v, "", "  ")
}

// ToJsonStr 保持向后兼容
func ToJsonStr(v interface{}) string {
	result, _ := ToPrettyJSON(v)
	return result
}

// FromJSON JSON字节数组转对象
func FromJSON(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}

// FromJSONString JSON字符串转对象
func FromJSONString(jsonStr string, v interface{}) error {
	return json.Unmarshal([]byte(jsonStr), v)
}

// IsValidJSON 判断字符串是否为有效的JSON
func IsValidJSON(jsonStr string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(jsonStr), &js) == nil
}

// GetValue 从JSON字符串中获取指定路径的值
func GetValue(jsonStr, path string) (interface{}, error) {
	var data interface{}
	if err := FromJSONString(jsonStr, &data); err != nil {
		return nil, err
	}
	
	return getValueByPath(data, path)
}

// getValueByPath 根据路径获取值，支持 "key1.key2[0].key3" 格式
func getValueByPath(data interface{}, path string) (interface{}, error) {
	if path == "" {
		return data, nil
	}
	
	parts := strings.Split(path, ".")
	current := data
	
	for _, part := range parts {
		// 处理数组索引，如 "key[0]"
		if strings.Contains(part, "[") && strings.Contains(part, "]") {
			// 分离键名和索引
			keyEnd := strings.Index(part, "[")
			key := part[:keyEnd]
			indexPart := part[keyEnd+1 : len(part)-1]
			
			// 先获取键对应的值
			if key != "" {
				current = getMapValue(current, key)
				if current == nil {
					return nil, fmt.Errorf("键 '%s' 不存在", key)
				}
			}
			
			// 处理数组索引
			index, err := strconv.Atoi(indexPart)
			if err != nil {
				return nil, fmt.Errorf("无效的数组索引: %s", indexPart)
			}
			
			current = getArrayValue(current, index)
			if current == nil {
				return nil, fmt.Errorf("数组索引 %d 超出范围", index)
			}
		} else {
			// 普通键访问
			current = getMapValue(current, part)
			if current == nil {
				return nil, fmt.Errorf("键 '%s' 不存在", part)
			}
		}
	}
	
	return current, nil
}

// getMapValue 从map中获取值
func getMapValue(data interface{}, key string) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		return v[key]
	case map[interface{}]interface{}:
		return v[key]
	default:
		return nil
	}
}

// getArrayValue 从数组中获取值
func getArrayValue(data interface{}, index int) interface{} {
	switch v := data.(type) {
	case []interface{}:
		if index >= 0 && index < len(v) {
			return v[index]
		}
	}
	return nil
}
// SetValue 在JSON字符串中设置指定路径的值
func SetValue(jsonStr, path string, value interface{}) (string, error) {
	var data interface{}
	if err := FromJSONString(jsonStr, &data); err != nil {
		return "", err
	}
	
	if err := setValueByPath(&data, path, value); err != nil {
		return "", err
	}
	
	return ToJSONString(data)
}

// setValueByPath 根据路径设置值
func setValueByPath(data *interface{}, path string, value interface{}) error {
	if path == "" {
		*data = value
		return nil
	}
	
	parts := strings.Split(path, ".")
	current := *data
	
	// 确保根对象是map
	if current == nil {
		current = make(map[string]interface{})
		*data = current
	}
	
	// 遍历到倒数第二层
	for i, part := range parts[:len(parts)-1] {
		if strings.Contains(part, "[") && strings.Contains(part, "]") {
			// 处理数组情况
			keyEnd := strings.Index(part, "[")
			key := part[:keyEnd]
			indexPart := part[keyEnd+1 : len(part)-1]
			
			if key != "" {
				current = ensureMapKey(&current, key)
			}
			
			index, err := strconv.Atoi(indexPart)
			if err != nil {
				return fmt.Errorf("无效的数组索引: %s", indexPart)
			}
			
			current = ensureArrayIndex(&current, index)
		} else {
			current = ensureMapKey(&current, part)
		}
		
		if i == 0 {
			*data = current
		}
	}
	
	// 设置最后一层的值
	lastPart := parts[len(parts)-1]
	if strings.Contains(lastPart, "[") && strings.Contains(lastPart, "]") {
		keyEnd := strings.Index(lastPart, "[")
		key := lastPart[:keyEnd]
		indexPart := lastPart[keyEnd+1 : len(lastPart)-1]
		
		if key != "" {
			current = ensureMapKey(&current, key)
		}
		
		index, err := strconv.Atoi(indexPart)
		if err != nil {
			return fmt.Errorf("无效的数组索引: %s", indexPart)
		}
		
		setArrayValue(&current, index, value)
	} else {
		setMapValue(&current, lastPart, value)
	}
	
	return nil
}

// ensureMapKey 确保map中存在指定键
func ensureMapKey(data *interface{}, key string) interface{} {
	m, ok := (*data).(map[string]interface{})
	if !ok {
		m = make(map[string]interface{})
		*data = m
	}
	
	if _, exists := m[key]; !exists {
		m[key] = make(map[string]interface{})
	}
	
	return m[key]
}

// ensureArrayIndex 确保数组中存在指定索引
func ensureArrayIndex(data *interface{}, index int) interface{} {
	arr, ok := (*data).([]interface{})
	if !ok {
		arr = make([]interface{}, index+1)
		*data = arr
	}
	
	// 扩展数组长度
	for len(arr) <= index {
		arr = append(arr, nil)
	}
	*data = arr
	
	if arr[index] == nil {
		arr[index] = make(map[string]interface{})
	}
	
	return arr[index]
}

// setMapValue 设置map中的值
func setMapValue(data *interface{}, key string, value interface{}) {
	m, ok := (*data).(map[string]interface{})
	if !ok {
		m = make(map[string]interface{})
		*data = m
	}
	m[key] = value
}

// setArrayValue 设置数组中的值
func setArrayValue(data *interface{}, index int, value interface{}) {
	arr, ok := (*data).([]interface{})
	if !ok || len(arr) <= index {
		newArr := make([]interface{}, index+1)
		if ok {
			copy(newArr, arr)
		}
		arr = newArr
		*data = arr
	}
	arr[index] = value
}

// Merge 合并两个JSON对象
func Merge(json1, json2 string) (string, error) {
	var obj1, obj2 map[string]interface{}
	
	if err := FromJSONString(json1, &obj1); err != nil {
		return "", fmt.Errorf("解析第一个JSON失败: %v", err)
	}
	
	if err := FromJSONString(json2, &obj2); err != nil {
		return "", fmt.Errorf("解析第二个JSON失败: %v", err)
	}
	
	merged := mergeMaps(obj1, obj2)
	return ToJSONString(merged)
}

// mergeMaps 递归合并两个map
func mergeMaps(map1, map2 map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	
	// 复制第一个map
	for k, v := range map1 {
		result[k] = v
	}
	
	// 合并第二个map
	for k, v := range map2 {
		if existing, exists := result[k]; exists {
			// 如果两个值都是map，递归合并
			if existingMap, ok1 := existing.(map[string]interface{}); ok1 {
				if newMap, ok2 := v.(map[string]interface{}); ok2 {
					result[k] = mergeMaps(existingMap, newMap)
					continue
				}
			}
		}
		// 否则直接覆盖
		result[k] = v
	}
	
	return result
}

// Clone 深度克隆JSON对象
func Clone(jsonStr string) (string, error) {
	var data interface{}
	if err := FromJSONString(jsonStr, &data); err != nil {
		return "", err
	}
	return ToJSONString(data)
}

// Minify 压缩JSON字符串（移除空白字符）
func Minify(jsonStr string) (string, error) {
	var data interface{}
	if err := FromJSONString(jsonStr, &data); err != nil {
		return "", err
	}
	return ToJSONString(data)
}

// HasKey 检查JSON对象是否包含指定键
func HasKey(jsonStr, key string) bool {
	_, err := GetValue(jsonStr, key)
	return err == nil
}

// GetKeys 获取JSON对象的所有键
func GetKeys(jsonStr string) ([]string, error) {
	var data map[string]interface{}
	if err := FromJSONString(jsonStr, &data); err != nil {
		return nil, err
	}
	
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	return keys, nil
}

// Size 获取JSON对象或数组的大小
func Size(jsonStr string) (int, error) {
	var data interface{}
	if err := FromJSONString(jsonStr, &data); err != nil {
		return 0, err
	}
	
	switch v := data.(type) {
	case map[string]interface{}:
		return len(v), nil
	case []interface{}:
		return len(v), nil
	default:
		return 0, fmt.Errorf("JSON不是对象或数组")
	}
}