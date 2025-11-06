package cronutil

import (
	"context"
	"sync"

	"github.com/robfig/cron/v3"
)

type Croner struct {
	cron   *cron.Cron
	wg     sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc
}

func New() *Croner {
	c := cron.New(cron.WithSeconds())
	ctx, cancel := context.WithCancel(context.Background())
	return &Croner{cron: c, ctx: ctx, cancel: cancel}
}

func (c *Croner) AddFunc(expr string, fn func()) {
	c.cron.AddFunc(expr, func() {
		c.wg.Add(1)
		defer c.wg.Done()
		fn()
	})
}

func (c *Croner) Start() {
	c.cron.Start()
}

func (c *Croner) Stop() {
	c.cron.Stop()
	c.cancel()
	c.wg.Wait()
}
// Job 定时任务接口
type Job interface {
	Run()
}

// AddJob 添加Job接口任务
func (c *Croner) AddJob(expr string, job Job) (cron.EntryID, error) {
	return c.cron.AddJob(expr, job)
}

// AddFuncWithID 添加函数任务并返回ID
func (c *Croner) AddFuncWithID(expr string, fn func()) (cron.EntryID, error) {
	return c.cron.AddFunc(expr, func() {
		c.wg.Add(1)
		defer c.wg.Done()
		fn()
	})
}

// Remove 移除指定任务
func (c *Croner) Remove(id cron.EntryID) {
	c.cron.Remove(id)
}

// GetEntries 获取所有任务
func (c *Croner) GetEntries() []cron.Entry {
	return c.cron.Entries()
}

// IsRunning 检查是否正在运行
func (c *Croner) IsRunning() bool {
	entries := c.cron.Entries()
	return len(entries) > 0
}

// Size 获取任务数量
func (c *Croner) Size() int {
	return len(c.cron.Entries())
}

// Clear 清空所有任务
func (c *Croner) Clear() {
	entries := c.cron.Entries()
	for _, entry := range entries {
		c.cron.Remove(entry.ID)
	}
}

// 全局默认实例
var defaultCron = New()

// 全局便捷函数

// AddFunc 添加全局定时任务
func AddFunc(expr string, fn func()) (cron.EntryID, error) {
	return defaultCron.AddFuncWithID(expr, fn)
}

// AddJob 添加全局Job任务
func AddJob(expr string, job Job) (cron.EntryID, error) {
	return defaultCron.AddJob(expr, job)
}

// Start 启动全局定时任务
func Start() {
	defaultCron.Start()
}

// Stop 停止全局定时任务
func Stop() {
	defaultCron.Stop()
}

// Remove 移除全局任务
func Remove(id cron.EntryID) {
	defaultCron.Remove(id)
}

// GetEntries 获取全局任务列表
func GetEntries() []cron.Entry {
	return defaultCron.GetEntries()
}

// IsRunning 检查全局任务是否运行
func IsRunning() bool {
	return defaultCron.IsRunning()
}

// Size 获取全局任务数量
func Size() int {
	return defaultCron.Size()
}

// Clear 清空全局任务
func Clear() {
	defaultCron.Clear()
}