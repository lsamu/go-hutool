package payutil

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

// PaymentProvider 支付提供商枚举
type PaymentProvider string

const (
	// 国内支付
	Alipay   PaymentProvider = "alipay"   // 支付宝
	WeChat   PaymentProvider = "wechat"   // 微信支付
	UnionPay PaymentProvider = "unionpay" // 银联支付
	JDPay    PaymentProvider = "jdpay"    // 京东支付
	HuaweiPay PaymentProvider = "huawei"  // 华为支付
	BaiduPay PaymentProvider = "baidu"    // 百度支付
	
	// 国外支付
	PayPal PaymentProvider = "paypal" // PayPal
	Stripe PaymentProvider = "stripe" // Stripe
	Square PaymentProvider = "square" // Square
)

// PaymentMethod 支付方式
type PaymentMethod string

const (
	// 支付方式
	QRCode     PaymentMethod = "qrcode"     // 扫码支付
	H5         PaymentMethod = "h5"         // H5支付
	APP        PaymentMethod = "app"        // APP支付
	Web        PaymentMethod = "web"        // 网页支付
	MiniProgram PaymentMethod = "miniprogram" // 小程序支付
	CreditCard PaymentMethod = "creditcard" // 信用卡支付
	DebitCard  PaymentMethod = "debitcard"  // 借记卡支付
)

// Currency 货币类型
type Currency string

const (
	CNY Currency = "CNY" // 人民币
	USD Currency = "USD" // 美元
	EUR Currency = "EUR" // 欧元
	JPY Currency = "JPY" // 日元
	GBP Currency = "GBP" // 英镑
	HKD Currency = "HKD" // 港币
)

// PaymentStatus 支付状态
type PaymentStatus string

const (
	StatusPending   PaymentStatus = "pending"   // 待支付
	StatusPaid      PaymentStatus = "paid"      // 已支付
	StatusFailed    PaymentStatus = "failed"    // 支付失败
	StatusCancelled PaymentStatus = "cancelled" // 已取消
	StatusRefunded  PaymentStatus = "refunded"  // 已退款
	StatusExpired   PaymentStatus = "expired"   // 已过期
)

// PaymentRequest 支付请求
type PaymentRequest struct {
	OrderID     string            `json:"order_id"`     // 订单ID
	Amount      int64             `json:"amount"`       // 金额（分）
	Currency    Currency          `json:"currency"`     // 货币
	Subject     string            `json:"subject"`      // 商品标题
	Description string            `json:"description"`  // 商品描述
	NotifyURL   string            `json:"notify_url"`   // 异步通知URL
	ReturnURL   string            `json:"return_url"`   // 同步返回URL
	Method      PaymentMethod     `json:"method"`       // 支付方式
	Extra       map[string]string `json:"extra"`        // 额外参数
	ExpireTime  *time.Time        `json:"expire_time"`  // 过期时间
}

// PaymentResponse 支付响应
type PaymentResponse struct {
	Success     bool              `json:"success"`      // 是否成功
	PaymentID   string            `json:"payment_id"`   // 支付ID
	OrderID     string            `json:"order_id"`     // 订单ID
	PaymentURL  string            `json:"payment_url"`  // 支付URL
	QRCodeURL   string            `json:"qrcode_url"`   // 二维码URL
	FormData    map[string]string `json:"form_data"`    // 表单数据
	Message     string            `json:"message"`      // 消息
	Error       string            `json:"error"`        // 错误信息
	Extra       map[string]string `json:"extra"`        // 额外数据
}

// PaymentNotification 支付通知
type PaymentNotification struct {
	Provider    PaymentProvider   `json:"provider"`     // 支付提供商
	PaymentID   string            `json:"payment_id"`   // 支付ID
	OrderID     string            `json:"order_id"`     // 订单ID
	Amount      int64             `json:"amount"`       // 金额（分）
	Currency    Currency          `json:"currency"`     // 货币
	Status      PaymentStatus     `json:"status"`       // 支付状态
	PaidTime    *time.Time        `json:"paid_time"`    // 支付时间
	TradeNo     string            `json:"trade_no"`     // 交易号
	BuyerID     string            `json:"buyer_id"`     // 买家ID
	Extra       map[string]string `json:"extra"`        // 额外数据
	RawData     map[string]string `json:"raw_data"`     // 原始数据
}

// PaymentConfig 支付配置
type PaymentConfig struct {
	Provider    PaymentProvider   `json:"provider"`     // 支付提供商
	AppID       string            `json:"app_id"`       // 应用ID
	AppSecret   string            `json:"app_secret"`   // 应用密钥
	MerchantID  string            `json:"merchant_id"`  // 商户ID
	PrivateKey  string            `json:"private_key"`  // 私钥
	PublicKey   string            `json:"public_key"`   // 公钥
	APIKey      string            `json:"api_key"`      // API密钥
	Sandbox     bool              `json:"sandbox"`      // 是否沙箱环境
	Extra       map[string]string `json:"extra"`        // 额外配置
}

// PaymentClient 支付客户端接口
type PaymentClient interface {
	// CreatePayment 创建支付
	CreatePayment(req *PaymentRequest) (*PaymentResponse, error)
	
	// QueryPayment 查询支付状态
	QueryPayment(orderID string) (*PaymentNotification, error)
	
	// RefundPayment 退款
	RefundPayment(orderID string, amount int64, reason string) (*PaymentResponse, error)
	
	// VerifyNotification 验证支付通知
	VerifyNotification(data map[string]string) (*PaymentNotification, error)
	
	// GetProvider 获取支付提供商
	GetProvider() PaymentProvider
}

// BaseClient 基础支付客户端
type BaseClient struct {
	Config *PaymentConfig
}

// NewBaseClient 创建基础客户端
func NewBaseClient(config *PaymentConfig) *BaseClient {
	return &BaseClient{Config: config}
}

// GetProvider 获取支付提供商
func (c *BaseClient) GetProvider() PaymentProvider {
	return c.Config.Provider
}

// 工具函数

// FormatAmount 格式化金额（元转分）
func FormatAmount(yuan float64) int64 {
	return int64(yuan * 100)
}

// ParseAmount 解析金额（分转元）
func ParseAmount(fen int64) float64 {
	return float64(fen) / 100
}

// GenerateOrderID 生成订单ID
func GenerateOrderID(prefix string) string {
	timestamp := time.Now().Unix()
	if prefix == "" {
		prefix = "ORDER"
	}
	return fmt.Sprintf("%s%d", prefix, timestamp)
}

// SignMD5 MD5签名
func SignMD5(params map[string]string, key string) string {
	// 排序参数
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" && params[k] != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	
	// 构建签名字符串
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
	}
	signStr := strings.Join(parts, "&") + "&key=" + key
	
	// MD5签名
	hash := md5.Sum([]byte(signStr))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// SignSHA256 SHA256签名
func SignSHA256(params map[string]string, key string) string {
	// 排序参数
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" && params[k] != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	
	// 构建签名字符串
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
	}
	signStr := strings.Join(parts, "&") + "&key=" + key
	
	// SHA256签名
	hash := sha256.Sum256([]byte(signStr))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// VerifyMD5Sign 验证MD5签名
func VerifyMD5Sign(params map[string]string, key string) bool {
	sign := params["sign"]
	if sign == "" {
		return false
	}
	
	expectedSign := SignMD5(params, key)
	return strings.ToUpper(sign) == expectedSign
}

// VerifySHA256Sign 验证SHA256签名
func VerifySHA256Sign(params map[string]string, key string) bool {
	sign := params["sign"]
	if sign == "" {
		return false
	}
	
	expectedSign := SignSHA256(params, key)
	return strings.ToUpper(sign) == expectedSign
}

// BuildQueryString 构建查询字符串
func BuildQueryString(params map[string]string) string {
	values := url.Values{}
	for k, v := range params {
		if v != "" {
			values.Set(k, v)
		}
	}
	return values.Encode()
}

// ParseQueryString 解析查询字符串
func ParseQueryString(query string) map[string]string {
	values, _ := url.ParseQuery(query)
	result := make(map[string]string)
	for k, v := range values {
		if len(v) > 0 {
			result[k] = v[0]
		}
	}
	return result
}

// ToJSON 转换为JSON字符串
func ToJSON(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}

// FromJSON 从JSON字符串解析
func FromJSON(jsonStr string, v interface{}) error {
	return json.Unmarshal([]byte(jsonStr), v)
}

// IsValidCurrency 验证货币类型
func IsValidCurrency(currency Currency) bool {
	validCurrencies := []Currency{CNY, USD, EUR, JPY, GBP, HKD}
	for _, c := range validCurrencies {
		if c == currency {
			return true
		}
	}
	return false
}

// GetCurrencySymbol 获取货币符号
func GetCurrencySymbol(currency Currency) string {
	symbols := map[Currency]string{
		CNY: "¥",
		USD: "$",
		EUR: "€",
		JPY: "¥",
		GBP: "£",
		HKD: "HK$",
	}
	return symbols[currency]
}

// FormatMoney 格式化金额显示
func FormatMoney(amount int64, currency Currency) string {
	symbol := GetCurrencySymbol(currency)
	yuan := ParseAmount(amount)
	return fmt.Sprintf("%s%.2f", symbol, yuan)
}