package tests

import (
	"testing"

	"github.com/lsamu/go-hutool/strutil"
	"github.com/lsamu/go-hutool/storageutil"
)

func TestBasicFunctionality(t *testing.T) {
	t.Run("StrUtil", func(t *testing.T) {
		if !strutil.IsEmpty("") {
			t.Error("IsEmpty should return true for empty string")
		}
		
		if strutil.IsEmpty("hello") {
			t.Error("IsEmpty should return false for non-empty string")
		}
		
		result := strutil.ToCamelCase("hello_world")
		expected := "helloWorld"
		if result != expected {
			t.Errorf("ToCamelCase returned %s, expected %s", result, expected)
		}
	})

	t.Run("StorageUtil", func(t *testing.T) {
		// 测试内存存储
		storage := storageutil.NewMemoryStorage()
		defer storage.Close()

		key := "test.txt"
		data := []byte("Hello, Storage!")

		// 存储数据
		err := storage.Put(key, data)
		if err != nil {
			t.Fatalf("Put failed: %v", err)
		}

		// 获取数据
		result, err := storage.Get(key)
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}

		if string(result) != string(data) {
			t.Errorf("Get returned %s, expected %s", string(result), string(data))
		}

		// 检查存在性
		exists, err := storage.Exists(key)
		if err != nil {
			t.Fatalf("Exists failed: %v", err)
		}

		if !exists {
			t.Error("File should exist")
		}
	})

	t.Run("StorageFactory", func(t *testing.T) {
		factory := storageutil.NewStorageFactory()
		
		// 测试支持的类型
		types := factory.GetSupportedTypes()
		if len(types) == 0 {
			t.Error("Factory should support at least one storage type")
		}

		// 创建内存存储
		config := &storageutil.StorageConfig{
			Type: "memory",
		}

		storage, err := factory.Create(config)
		if err != nil {
			t.Fatalf("Create memory storage failed: %v", err)
		}
		defer storage.Close()

		// 测试基本功能
		err = storage.Put("test.txt", []byte("factory test"))
		if err != nil {
			t.Fatalf("Put failed: %v", err)
		}

		data, err := storage.Get("test.txt")
		if err != nil {
			t.Fatalf("Get failed: %v", err)
		}

		if string(data) != "factory test" {
			t.Errorf("Get returned %s, expected %s", string(data), "factory test")
		}
	})
}