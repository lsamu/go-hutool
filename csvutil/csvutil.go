package csvutil

import (
	"encoding/csv"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

// WriteCSV 写入CSV文件
func WriteCSV(path string, data [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	
	w := csv.NewWriter(f)
	defer w.Flush()
	return w.WriteAll(data)
}

// ReadCSV 读取CSV文件
func ReadCSV(path string) ([][]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	
	r := csv.NewReader(f)
	return r.ReadAll()
}

// WriteWithHeader 带表头写入CSV
func WriteWithHeader(path string, headers []string, data [][]string) error {
	allData := make([][]string, 0, len(data)+1)
	allData = append(allData, headers)
	allData = append(allData, data...)
	return WriteCSV(path, allData)
}

// ReadWithHeader 带表头读取CSV，返回表头和数据
func ReadWithHeader(path string) ([]string, [][]string, error) {
	data, err := ReadCSV(path)
	if err != nil {
		return nil, nil, err
	}
	
	if len(data) == 0 {
		return []string{}, [][]string{}, nil
	}
	
	headers := data[0]
	rows := data[1:]
	return headers, rows, nil
}

// AppendCSV 追加CSV数据
func AppendCSV(path string, data [][]string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	
	w := csv.NewWriter(f)
	defer w.Flush()
	return w.WriteAll(data)
}

// ParseStruct 结构体切片转CSV
func ParseStruct(data interface{}) ([][]string, error) {
	v := reflect.ValueOf(data)
	if v.Kind() != reflect.Slice {
		return nil, fmt.Errorf("data must be a slice")
	}
	
	if v.Len() == 0 {
		return [][]string{}, nil
	}
	
	// 获取结构体类型
	elemType := v.Type().Elem()
	if elemType.Kind() == reflect.Ptr {
		elemType = elemType.Elem()
	}
	
	if elemType.Kind() != reflect.Struct {
		return nil, fmt.Errorf("slice elements must be structs")
	}
	
	// 生成表头
	var headers []string
	var fieldIndices []int
	
	for i := 0; i < elemType.NumField(); i++ {
		field := elemType.Field(i)
		if field.IsExported() {
			tag := field.Tag.Get("csv")
			if tag == "-" {
				continue
			}
			
			name := tag
			if name == "" {
				name = field.Name
			}
			
			headers = append(headers, name)
			fieldIndices = append(fieldIndices, i)
		}
	}
	
	// 生成数据行
	result := make([][]string, 0, v.Len()+1)
	result = append(result, headers)
	
	for i := 0; i < v.Len(); i++ {
		elem := v.Index(i)
		if elem.Kind() == reflect.Ptr {
			if elem.IsNil() {
				continue
			}
			elem = elem.Elem()
		}
		
		row := make([]string, len(fieldIndices))
		for j, fieldIndex := range fieldIndices {
			fieldValue := elem.Field(fieldIndex)
			row[j] = formatValue(fieldValue)
		}
		result = append(result, row)
	}
	
	return result, nil
}

// formatValue 格式化字段值为字符串
func formatValue(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	default:
		return fmt.Sprintf("%v", v.Interface())
	}
}

// ToStruct CSV转结构体切片
func ToStruct(path string, result interface{}) error {
	headers, data, err := ReadWithHeader(path)
	if err != nil {
		return err
	}
	
	return parseToStruct(headers, data, result)
}

// parseToStruct 解析数据到结构体
func parseToStruct(headers []string, data [][]string, result interface{}) error {
	rv := reflect.ValueOf(result)
	if rv.Kind() != reflect.Ptr || rv.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("result must be a pointer to slice")
	}
	
	sliceValue := rv.Elem()
	sliceType := sliceValue.Type()
	elemType := sliceType.Elem()
	
	isPtr := false
	if elemType.Kind() == reflect.Ptr {
		isPtr = true
		elemType = elemType.Elem()
	}
	
	if elemType.Kind() != reflect.Struct {
		return fmt.Errorf("slice elements must be structs")
	}
	
	// 建立字段映射
	fieldMap := make(map[string]int)
	for i := 0; i < elemType.NumField(); i++ {
		field := elemType.Field(i)
		if !field.IsExported() {
			continue
		}
		
		tag := field.Tag.Get("csv")
		if tag == "-" {
			continue
		}
		
		name := tag
		if name == "" {
			name = field.Name
		}
		
		fieldMap[name] = i
	}
	
	// 解析数据
	for _, row := range data {
		elemValue := reflect.New(elemType).Elem()
		
		for colIndex, header := range headers {
			if colIndex >= len(row) {
				continue
			}
			
			if fieldIndex, exists := fieldMap[header]; exists {
				field := elemValue.Field(fieldIndex)
				if field.CanSet() {
					err := setFieldValue(field, row[colIndex])
					if err != nil {
						return fmt.Errorf("error setting field %s: %v", header, err)
					}
				}
			}
		}
		
		if isPtr {
			sliceValue.Set(reflect.Append(sliceValue, elemValue.Addr()))
		} else {
			sliceValue.Set(reflect.Append(sliceValue, elemValue))
		}
	}
	
	return nil
}

// setFieldValue 设置字段值
func setFieldValue(field reflect.Value, value string) error {
	value = strings.TrimSpace(value)
	
	switch field.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if value == "" {
			field.SetInt(0)
		} else {
			intVal, err := strconv.ParseInt(value, 10, 64)
			if err != nil {
				return err
			}
			field.SetInt(intVal)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if value == "" {
			field.SetUint(0)
		} else {
			uintVal, err := strconv.ParseUint(value, 10, 64)
			if err != nil {
				return err
			}
			field.SetUint(uintVal)
		}
	case reflect.Float32, reflect.Float64:
		if value == "" {
			field.SetFloat(0)
		} else {
			floatVal, err := strconv.ParseFloat(value, 64)
			if err != nil {
				return err
			}
			field.SetFloat(floatVal)
		}
	case reflect.Bool:
		if value == "" {
			field.SetBool(false)
		} else {
			boolVal, err := strconv.ParseBool(value)
			if err != nil {
				return err
			}
			field.SetBool(boolVal)
		}
	default:
		return fmt.Errorf("unsupported field type: %v", field.Kind())
	}
	
	return nil
}
