# Go-Hutool

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Build Status](https://img.shields.io/badge/Build-Passing-brightgreen.svg)](https://github.com/lsamu/go-hutool)

Go-Hutool 是一个功能丰富的 Go 语言工具库，提供了字符串处理、日期时间、文件操作、HTTP 请求、JSON 处理、加密解密、随机生成、缓存管理、配置读取、支付集成、存储服务、第三方登录等常用功能。

## ✨ 特性

- 🚀 **高性能** - 优化的算法和数据结构
- 🛡️ **类型安全** - 完整的类型定义和错误处理
- 📦 **模块化** - 按功能分包，按需引入
- 🔧 **易用性** - 简洁的 API 设计
- 🌍 **国际化** - 支持多种支付和登录提供商
- ⚡ **零依赖** - 核心功能无外部依赖

## 📦 安装

```bash
go get github.com/lsamu/go-hutool
```

## 🚀 快速开始

```go
package main

import (
    "fmt"
    "github.com/lsamu/go-hutool/strutil"
    "github.com/lsamu/go-hutool/dateutil"
    "github.com/lsamu/go-hutool/randomutil"
)

func main() {
    // 字符串工具
    fmt.Println(strutil.ToCamelCase("hello_world")) // helloWorld
    
    // 日期工具
    now := dateutil.Now()
    fmt.Println(dateutil.Format(now, "2006-01-02 15:04:05"))
    
    // 随机工具
    fmt.Println(randomutil.UUID()) // 生成 UUID
}
```

## 📚 功能模块

### 🔤 字符串工具 (strutil)
```go
import "github.com/lsamu/go-hutool/strutil"

// 判断字符串状态
strutil.IsEmpty("  ")           // true
strutil.IsBlank("")             // true

// 字符串转换
strutil.ToCamelCase("hello_world")  // helloWorld
strutil.ToSnakeCase("HelloWorld")   // hello_world
strutil.Reverse("Hello")            // olleH

// 字符串操作
strutil.Sub("Hello World", 0, 5)    // Hello
strutil.Repeat("Go", 3)             // GoGoGo
```

### 📅 日期时间工具 (dateutil)
```go
import "github.com/lsamu/go-hutool/dateutil"

// 时间获取
now := dateutil.Now()
dateutil.BeginOfDay(now)        // 今天开始
dateutil.EndOfMonth(now)        // 月末时间

// 时间格式化
dateutil.Format(now, "2006-01-02")
dateutil.Parse("2024-01-01", "2006-01-02")

// 时间计算
dateutil.Age(birthDate)         // 计算年龄
dateutil.Between(start, end)    // 时间差
dateutil.IsLeapYear(2024)       // 判断闰年
```

### 📁 文件工具 (fileutil)
```go
import "github.com/lsamu/go-hutool/fileutil"

// 文件读写
fileutil.WriteString("test.txt", "Hello")
content, _ := fileutil.ReadString("test.txt")

// 文件操作
fileutil.Copy("src.txt", "dst.txt")
fileutil.Move("old.txt", "new.txt")
fileutil.Delete("temp.txt")

// 文件信息
fileutil.Exists("file.txt")     // 文件是否存在
fileutil.Size("file.txt")       // 文件大小
fileutil.IsDir("path")          // 是否为目录
```

### 🌐 HTTP 工具 (httputil)
```go
import "github.com/lsamu/go-hutool/httputil"

// HTTP 请求
resp, _ := httputil.Get("https://api.example.com")
resp, _ := httputil.Post("https://api.example.com", data)
resp, _ := httputil.PostJSON("https://api.example.com", jsonData)

// 文件操作
httputil.Download("https://example.com/file.zip", "local.zip")
httputil.Upload("https://api.example.com/upload", "file.txt")

// 请求配置
client := httputil.NewClient()
client.SetTimeout(30 * time.Second)
client.SetHeaders(map[string]string{"Authorization": "Bearer token"})
```

### 🔧 JSON 工具 (jsonutil)
```go
import "github.com/lsamu/go-hutool/jsonutil"

// JSON 转换
jsonStr, _ := jsonutil.ToJSON(data)
jsonutil.FromJSON(jsonStr, &result)

// JSON 操作
value := jsonutil.GetValue(jsonStr, "user.name")
newJson := jsonutil.SetValue(jsonStr, "user.age", 25)
merged := jsonutil.Merge(json1, json2)
```

### 🔐 加密工具 (secureutil)
```go
import "github.com/lsamu/go-hutool/secureutil"

// 哈希加密
secureutil.Md5("password")      // MD5
secureutil.Sha256("data")       // SHA256

// Base64 编解码
encoded := secureutil.Base64EncodeString("text")
decoded := secureutil.Base64DecodeString(encoded)

// AES 加解密
key := secureutil.GenerateAESKey()
encrypted := secureutil.AESEncrypt("data", key)
decrypted := secureutil.AESDecrypt(encrypted, key)
```

### 🎲 随机工具 (randomutil)
```go
import "github.com/lsamu/go-hutool/randomutil"

// 随机生成
randomutil.UUID()                           // UUID
randomutil.RandomString(8)                  // 随机字符串
randomutil.RandomInt(1, 100)               // 随机整数
randomutil.RandomFloat(0.0, 1.0)           // 随机浮点数

// 随机选择
items := []string{"a", "b", "c"}
randomutil.RandomChoice(items)              // 随机选择
randomutil.Shuffle(items)                   // 随机打乱
```

### 💾 缓存工具 (cacheutil)
```go
import "github.com/lsamu/go-hutool/cacheutil"

// 基础缓存
cacheutil.Set("key", "value")
value, exists := cacheutil.Get("key")

// 带过期时间
cacheutil.SetWithTTL("temp", "value", 5*time.Minute)

// 缓存管理
cacheutil.Delete("key")
cacheutil.Clear()
cacheutil.Size()
```

### ⚙️ 配置工具 (setting)
```go
import "github.com/lsamu/go-hutool/setting"

// 加载配置
cfg, _ := setting.LoadYAMLFile("config.yaml")
cfg, _ := setting.LoadJSONFile("config.json")

// 读取配置
name := cfg.GetString("app.name")
port := cfg.GetInt("server.port")
debug := cfg.GetBool("debug")

// 设置配置
cfg.Set("app.version", "1.0.0")
cfg.Save("config.yaml")
```

### ⏰ 定时任务 (cronutil)
```go
import "github.com/lsamu/go-hutool/cronutil"

// 创建定时任务
cron := cronutil.New()
cron.AddFunc("0 0 * * *", func() {
    fmt.Println("每天执行")
})
cron.Start()
defer cron.Stop()
```

### 📊 CSV 工具 (csvutil)
```go
import "github.com/lsamu/go-hutool/csvutil"

// CSV 读写
data := [][]string{{"Name", "Age"}, {"Alice", "25"}}
csvutil.WriteCSV("data.csv", data)
records, _ := csvutil.ReadCSV("data.csv")

// 结构体转换
csvutil.WriteWithHeader("users.csv", users)
csvutil.ReadWithHeader("users.csv", &users)
```

### 💳 支付工具 (payutil)

支持多种支付提供商：

**国内支付**
- 支付宝 (Alipay) - 扫码、H5、APP、网页支付
- 微信支付 (WeChat) - 扫码、H5、APP、小程序支付  
- 京东支付 (JDPay) - 扫码、H5、网页支付
- 华为支付 (HuaweiPay) - 扫码、H5、网页支付
- 百度支付 (BaiduPay) - 扫码、H5、网页支付

**国外支付**
- PayPal - 在线支付
- Stripe - 信用卡支付

```go
import "github.com/lsamu/go-hutool/payutil"

// 创建支付请求
req := &payutil.PaymentRequest{
    OrderID:     payutil.GenerateOrderID("SHOP"),
    Amount:      payutil.FormatAmount(99.99), // 转换为分
    Currency:    payutil.CNY,
    Subject:     "商品名称",
    Description: "商品描述",
    Method:      payutil.QRCode,
}

// 使用支付宝
alipay := payutil.NewAlipay(config)
result, _ := alipay.CreatePayment(req)

// 查询支付状态
status, _ := alipay.QueryPayment(req.OrderID)

// 处理退款
refund := &payutil.RefundRequest{
    OrderID:      req.OrderID,
    RefundAmount: req.Amount,
    Reason:       "用户申请退款",
}
alipay.RefundPayment(refund)
```

### 💾 存储工具 (storageutil)

支持多种存储类型：

**本地存储**
- 文件存储 (FileStorage)
- 内存存储 (MemoryStorage)  
- JSON 存储 (JSONStorage)

**云存储**
- 阿里云 OSS (AliOSS)
- 腾讯云 COS (TencentCOS)
- 七牛云 Kodo (QiniuKodo)
- MinIO (MinIO)

```go
import "github.com/lsamu/go-hutool/storageutil"

// 创建存储实例
storage := storageutil.NewMemoryStorage()
defer storage.Close()

// 存储操作
key := "files/document.txt"
data := []byte("Hello Storage!")

storage.Put(key, data)
content, _ := storage.Get(key)
exists, _ := storage.Exists(key)
storage.Delete(key)

// 使用云存储
builder := storageutil.NewStorageBuilder()
ossStorage, _ := builder.
    Type(storageutil.StorageTypeAliOSS).
    Endpoint("oss-cn-hangzhou.aliyuncs.com").
    AccessKey("your-access-key").
    SecretKey("your-secret-key").
    Bucket("your-bucket").
    Build()

// 存储管理器
manager := storageutil.NewStorageManager()
manager.Register("oss", ossStorage)
manager.Register("local", localStorage)
```

### 🔑 第三方登录 (threeloginutil)

支持多种登录提供商：

**国内登录**
- 微信登录 (WeChat)
- QQ 登录 (QQ)
- 微博登录 (Weibo)

**国外登录**  
- Google 登录 (Google)
- GitHub 登录 (GitHub)
- Facebook 登录 (Facebook)

```go
import "github.com/lsamu/go-hutool/threeloginutil"

// 微信登录示例
wechat := threeloginutil.NewWeChat(config)

// 获取授权 URL
authURL := wechat.GetAuthURL("state123")

// 处理回调，获取用户信息
token, _ := wechat.GetAccessToken("authorization_code")
userInfo, _ := wechat.GetUserInfo(token.AccessToken)

fmt.Printf("用户: %s, 头像: %s\n", userInfo.Nickname, userInfo.Avatar)

// 使用登录工厂
factory := threeloginutil.NewLoginFactory()
provider, _ := factory.CreateProvider("github", config)
```

### 🔒 线程安全工具 (threadutil)
```go
import "github.com/lsamu/go-hutool/threadutil"

// 安全的 goroutine
threadutil.GoSafe(func() {
    // 不会因为 panic 导致程序崩溃
    panic("something wrong")
})

// 协程池
pool := threadutil.NewPool(10)
pool.Submit(func() {
    // 任务执行
})
```

### 💻 运行时工具 (runtimeutil)
```go
import "github.com/lsamu/go-hutool/runtimeutil"

// 系统信息
fmt.Println("CPU 核心数:", runtimeutil.NumCPU())
fmt.Println("协程数量:", runtimeutil.NumGoroutine())
fmt.Println("Go 版本:", runtimeutil.Version())
fmt.Println("操作系统:", runtimeutil.GOOS())

// 内存统计
stats := runtimeutil.MemStats()
fmt.Printf("内存使用: %d KB\n", stats.Alloc/1024)
```

## 🎯 使用示例

运行项目中的 `main.go` 文件可以看到所有功能的演示：

```bash
go run main.go
```

## 📋 功能清单

- ✅ **137/139** 个功能点已实现 (98.6% 完成率)
- ✅ **13** 个核心模块
- ✅ **7** 种支付提供商
- ✅ **7** 种存储类型  
- ✅ **6** 种登录提供商

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙏 致谢

感谢所有为这个项目做出贡献的开发者！

---

**Go-Hutool** - 让 Go 开发更简单！ 🚀