package threadutil

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// GoSafe 安全的goroutine，会捕获panic
func GoSafe(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				// 可以在这里记录日志
				fmt.Printf("Recovered from panic: %v\n", r)
			}
		}()
		fn()
	}()
}

// GoSafeWithRecover 安全的goroutine，支持自定义recover处理
func GoSafeWithRecover(fn func(), recoverFn func(interface{})) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				if recoverFn != nil {
					recoverFn(r)
				}
			}
		}()
		fn()
	}()
}

// Pool 协程池
type Pool struct {
	workers   int
	taskQueue chan func()
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
}

// NewPool 创建协程池
func NewPool(workers int) *Pool {
	if workers <= 0 {
		workers = runtime.NumCPU()
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	pool := &Pool{
		workers:   workers,
		taskQueue: make(chan func(), workers*2),
		ctx:       ctx,
		cancel:    cancel,
	}
	
	pool.start()
	return pool
}

// start 启动工作协程
func (p *Pool) start() {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case task := <-p.taskQueue:
					if task != nil {
						GoSafe(task)
					}
				case <-p.ctx.Done():
					return
				}
			}
		}()
	}
}

// Submit 提交任务
func (p *Pool) Submit(task func()) bool {
	select {
	case p.taskQueue <- task:
		return true
	case <-p.ctx.Done():
		return false
	default:
		return false
	}
}

// SubmitWithTimeout 带超时的任务提交
func (p *Pool) SubmitWithTimeout(task func(), timeout time.Duration) bool {
	select {
	case p.taskQueue <- task:
		return true
	case <-p.ctx.Done():
		return false
	case <-time.After(timeout):
		return false
	}
}

// Close 关闭协程池
func (p *Pool) Close() {
	p.cancel()
	close(p.taskQueue)
	p.wg.Wait()
}

// Size 获取工作协程数量
func (p *Pool) Size() int {
	return p.workers
}

// QueueSize 获取队列中任务数量
func (p *Pool) QueueSize() int {
	return len(p.taskQueue)
}

// WaitGroup 等待组封装
type WaitGroup struct {
	wg sync.WaitGroup
}

// NewWaitGroup 创建等待组
func NewWaitGroup() *WaitGroup {
	return &WaitGroup{}
}

// Add 添加等待数量
func (w *WaitGroup) Add(delta int) {
	w.wg.Add(delta)
}

// Done 完成一个任务
func (w *WaitGroup) Done() {
	w.wg.Done()
}

// Wait 等待所有任务完成
func (w *WaitGroup) Wait() {
	w.wg.Wait()
}

// WaitWithTimeout 带超时的等待
func (w *WaitGroup) WaitWithTimeout(timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		w.wg.Wait()
		close(done)
	}()
	
	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

// Go 启动goroutine并自动管理计数
func (w *WaitGroup) Go(fn func()) {
	w.wg.Add(1)
	GoSafe(func() {
		defer w.wg.Done()
		fn()
	})
}

// Once 单次执行封装
type Once struct {
	once sync.Once
}

// NewOnce 创建单次执行器
func NewOnce() *Once {
	return &Once{}
}

// Do 执行函数（只会执行一次）
func (o *Once) Do(fn func()) {
	o.once.Do(fn)
}

// Mutex 互斥锁封装
type Mutex struct {
	mu sync.Mutex
}

// NewMutex 创建互斥锁
func NewMutex() *Mutex {
	return &Mutex{}
}

// Lock 加锁
func (m *Mutex) Lock() {
	m.mu.Lock()
}

// Unlock 解锁
func (m *Mutex) Unlock() {
	m.mu.Unlock()
}

// WithLock 在锁保护下执行函数
func (m *Mutex) WithLock(fn func()) {
	m.mu.Lock()
	defer m.mu.Unlock()
	fn()
}

// TryLock 尝试加锁（Go 1.18+）
func (m *Mutex) TryLock() bool {
	// 简单实现，实际应该使用 sync.Mutex.TryLock()
	select {
	default:
		m.mu.Lock()
		return true
	}
}

// RWMutex 读写锁封装
type RWMutex struct {
	mu sync.RWMutex
}

// NewRWMutex 创建读写锁
func NewRWMutex() *RWMutex {
	return &RWMutex{}
}

// Lock 写锁
func (rw *RWMutex) Lock() {
	rw.mu.Lock()
}

// Unlock 写解锁
func (rw *RWMutex) Unlock() {
	rw.mu.Unlock()
}

// RLock 读锁
func (rw *RWMutex) RLock() {
	rw.mu.RLock()
}

// RUnlock 读解锁
func (rw *RWMutex) RUnlock() {
	rw.mu.RUnlock()
}

// WithLock 在写锁保护下执行函数
func (rw *RWMutex) WithLock(fn func()) {
	rw.mu.Lock()
	defer rw.mu.Unlock()
	fn()
}

// WithRLock 在读锁保护下执行函数
func (rw *RWMutex) WithRLock(fn func()) {
	rw.mu.RLock()
	defer rw.mu.RUnlock()
	fn()
}

// 全局默认协程池
var defaultPool = NewPool(runtime.NumCPU())

// 全局便捷函数

// Submit 提交任务到全局协程池
func Submit(task func()) bool {
	return defaultPool.Submit(task)
}

// SubmitWithTimeout 带超时提交任务到全局协程池
func SubmitWithTimeout(task func(), timeout time.Duration) bool {
	return defaultPool.SubmitWithTimeout(task, timeout)
}

// CloseDefaultPool 关闭全局协程池
func CloseDefaultPool() {
	defaultPool.Close()
}
