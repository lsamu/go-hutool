package runtimeutil

import (
	"fmt"
	"runtime"
	"time"
)

// NumCPU 获取CPU核心数
func NumCPU() int {
	return runtime.NumCPU()
}

// NumGoroutine 获取当前协程数量
func NumGoroutine() int {
	return runtime.NumGoroutine()
}

// MemStats 内存统计信息
type MemStats struct {
	// 分配的内存
	Alloc      uint64 // 当前分配的字节数
	TotalAlloc uint64 // 累计分配的字节数
	Sys        uint64 // 从系统获取的字节数
	Lookups    uint64 // 指针查找次数
	Mallocs    uint64 // 分配次数
	Frees      uint64 // 释放次数
	
	// 堆内存
	HeapAlloc    uint64 // 堆上分配的字节数
	HeapSys      uint64 // 堆从系统获取的字节数
	HeapIdle     uint64 // 堆上空闲的字节数
	HeapInuse    uint64 // 堆上使用中的字节数
	HeapReleased uint64 // 释放给系统的字节数
	HeapObjects  uint64 // 堆上对象数量
	
	// 栈内存
	StackInuse uint64 // 栈使用的字节数
	StackSys   uint64 // 栈从系统获取的字节数
	
	// GC信息
	NextGC       uint64 // 下次GC的目标堆大小
	LastGC       uint64 // 上次GC的时间戳
	PauseTotalNs uint64 // GC暂停总时间（纳秒）
	NumGC        uint32 // GC次数
	NumForcedGC  uint32 // 强制GC次数
	GCCPUFraction float64 // GC占用的CPU时间比例
}

// GetMemStats 获取内存统计信息
func GetMemStats() *MemStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	return &MemStats{
		Alloc:         m.Alloc,
		TotalAlloc:    m.TotalAlloc,
		Sys:           m.Sys,
		Lookups:       m.Lookups,
		Mallocs:       m.Mallocs,
		Frees:         m.Frees,
		HeapAlloc:     m.HeapAlloc,
		HeapSys:       m.HeapSys,
		HeapIdle:      m.HeapIdle,
		HeapInuse:     m.HeapInuse,
		HeapReleased:  m.HeapReleased,
		HeapObjects:   m.HeapObjects,
		StackInuse:    m.StackInuse,
		StackSys:      m.StackSys,
		NextGC:        m.NextGC,
		LastGC:        m.LastGC,
		PauseTotalNs:  m.PauseTotalNs,
		NumGC:         m.NumGC,
		NumForcedGC:   m.NumForcedGC,
		GCCPUFraction: m.GCCPUFraction,
	}
}

// FormatBytes 格式化字节数为可读字符串
func FormatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// String 格式化内存统计信息
func (m *MemStats) String() string {
	return fmt.Sprintf(`Memory Stats:
  Alloc: %s
  TotalAlloc: %s
  Sys: %s
  HeapAlloc: %s
  HeapSys: %s
  HeapObjects: %d
  NumGC: %d
  GCCPUFraction: %.2f%%`,
		FormatBytes(m.Alloc),
		FormatBytes(m.TotalAlloc),
		FormatBytes(m.Sys),
		FormatBytes(m.HeapAlloc),
		FormatBytes(m.HeapSys),
		m.HeapObjects,
		m.NumGC,
		m.GCCPUFraction*100)
}

// GCStats GC统计信息
type GCStats struct {
	NumGC        uint32        // GC次数
	NumForcedGC  uint32        // 强制GC次数
	PauseTotalNs uint64        // 总暂停时间（纳秒）
	LastGC       time.Time     // 上次GC时间
	NextGC       uint64        // 下次GC目标大小
	CPUFraction  float64       // CPU使用比例
}

// GetGCStats 获取GC统计信息
func GetGCStats() *GCStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	
	return &GCStats{
		NumGC:        m.NumGC,
		NumForcedGC:  m.NumForcedGC,
		PauseTotalNs: m.PauseTotalNs,
		LastGC:       time.Unix(0, int64(m.LastGC)),
		NextGC:       m.NextGC,
		CPUFraction:  m.GCCPUFraction,
	}
}

// ForceGC 强制执行垃圾回收
func ForceGC() {
	runtime.GC()
}

// Version Go版本信息
func Version() string {
	return runtime.Version()
}

// GOOS 获取操作系统
func GOOS() string {
	return runtime.GOOS
}

// GOARCH 获取系统架构
func GOARCH() string {
	return runtime.GOARCH
}

// GOROOT 获取Go安装路径
func GOROOT() string {
	return runtime.GOROOT()
}

// Compiler 获取编译器名称
func Compiler() string {
	return runtime.Compiler
}

// SystemInfo 系统信息
type SystemInfo struct {
	Version    string `json:"version"`
	GOOS       string `json:"goos"`
	GOARCH     string `json:"goarch"`
	GOROOT     string `json:"goroot"`
	Compiler   string `json:"compiler"`
	NumCPU     int    `json:"num_cpu"`
	NumGoroutine int  `json:"num_goroutine"`
}

// GetSystemInfo 获取系统信息
func GetSystemInfo() *SystemInfo {
	return &SystemInfo{
		Version:      Version(),
		GOOS:         GOOS(),
		GOARCH:       GOARCH(),
		GOROOT:       GOROOT(),
		Compiler:     Compiler(),
		NumCPU:       NumCPU(),
		NumGoroutine: NumGoroutine(),
	}
}

// String 格式化系统信息
func (s *SystemInfo) String() string {
	return fmt.Sprintf(`System Info:
  Go Version: %s
  OS/Arch: %s/%s
  Compiler: %s
  GOROOT: %s
  CPU Cores: %d
  Goroutines: %d`,
		s.Version,
		s.GOOS,
		s.GOARCH,
		s.Compiler,
		s.GOROOT,
		s.NumCPU,
		s.NumGoroutine)
}

// PrintMemStats 打印内存统计信息
func PrintMemStats() {
	stats := GetMemStats()
	fmt.Println(stats.String())
}

// PrintSystemInfo 打印系统信息
func PrintSystemInfo() {
	info := GetSystemInfo()
	fmt.Println(info.String())
}

// PrintGCStats 打印GC统计信息
func PrintGCStats() {
	stats := GetGCStats()
	fmt.Printf(`GC Stats:
  NumGC: %d
  NumForcedGC: %d
  PauseTotalNs: %d ns
  LastGC: %s
  NextGC: %s
  CPUFraction: %.2f%%
`,
		stats.NumGC,
		stats.NumForcedGC,
		stats.PauseTotalNs,
		stats.LastGC.Format("2006-01-02 15:04:05"),
		FormatBytes(stats.NextGC),
		stats.CPUFraction*100)
}
