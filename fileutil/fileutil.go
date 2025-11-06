package fileutil

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

// WriteString 写入字符串到文件
func WriteString(path, content string) error {
	return os.WriteFile(path, []byte(content), 0644)
}

// ReadString 从文件读取字符串
func ReadString(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Copy 复制文件
func Copy(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	// 复制文件权限
	sourceInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.Chmod(dst, sourceInfo.Mode())
}

// Move 移动文件
func Move(src, dst string) error {
	return os.Rename(src, dst)
}

// Delete 删除文件或目录
func Delete(path string) error {
	return os.RemoveAll(path)
}

// Exists 判断文件或目录是否存在
func Exists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// IsFile 判断是否为文件
func IsFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

// IsDir 判断是否为目录
func IsDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}
// Size 获取文件大小
func Size(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// ListFiles 列出目录中的文件
func ListFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

// ListDirs 列出目录中的子目录
func ListDirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		}
	}
	return dirs, nil
}

// ListAll 列出目录中的所有文件和目录
func ListAll(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var items []string
	for _, entry := range entries {
		items = append(items, entry.Name())
	}
	return items, nil
}

// CreateDir 创建目录（包括父目录）
func CreateDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// GetExtension 获取文件扩展名
func GetExtension(filename string) string {
	ext := filepath.Ext(filename)
	if ext != "" && ext[0] == '.' {
		return ext[1:] // 去掉点号
	}
	return ext
}

// GetBaseName 获取文件名（不包含扩展名）
func GetBaseName(filename string) string {
	base := filepath.Base(filename)
	ext := filepath.Ext(base)
	if ext != "" {
		return base[:len(base)-len(ext)]
	}
	return base
}

// GetDir 获取文件所在目录
func GetDir(path string) string {
	return filepath.Dir(path)
}

// Join 连接路径
func Join(paths ...string) string {
	return filepath.Join(paths...)
}

// Abs 获取绝对路径
func Abs(path string) (string, error) {
	return filepath.Abs(path)
}

// WriteBytes 写入字节数据到文件
func WriteBytes(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}

// ReadBytes 从文件读取字节数据
func ReadBytes(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// AppendString 追加字符串到文件
func AppendString(path, content string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(content)
	return err
}

// Touch 创建空文件或更新文件时间
func Touch(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	return file.Close()
}

// IsEmpty 判断文件是否为空
func IsEmpty(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return info.Size() == 0, nil
}

// CopyDir 复制目录
func CopyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 计算目标路径
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(dstPath, info.Mode())
		}

		return Copy(path, dstPath)
	})
}

// GetFileLines 获取文件行数
func GetFileLines(path string) (int, error) {
	content, err := ReadString(path)
	if err != nil {
		return 0, err
	}
	
	lines := strings.Split(content, "\n")
	return len(lines), nil
}