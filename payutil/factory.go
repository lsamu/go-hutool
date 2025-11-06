package payutil

import (
	"fmt"
	"sync"
)

// PaymentFactory 支付工厂
type PaymentFactory struct {
	clients map[PaymentProvider]PaymentClient
	mu      sync.RWMutex
}

// NewPaymentFactory 创建支付工厂
func NewPaymentFactory() *PaymentFactory {
	return &PaymentFactory{
		clients: make(map[PaymentProvider]PaymentClient),
	}
}

// RegisterAlipay 注册支付宝客户端
func (f *PaymentFactory) RegisterAlipay(config *AlipayConfig) error {
	client, err := NewAlipayClient(config)
	if err != nil {
		return err
	}
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[Alipay] = client
	
	return nil
}

// RegisterWechat 注册微信支付客户端
func (f *PaymentFactory) RegisterWechat(config *WechatConfig) error {
	client := NewWechatClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[WeChat] = client
	
	return nil
}

// RegisterPayPal 注册PayPal客户端
func (f *PaymentFactory) RegisterPayPal(config *PayPalConfig) error {
	client := NewPayPalClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[PayPal] = client
	
	return nil
}

// RegisterStripe 注册Stripe客户端
func (f *PaymentFactory) RegisterStripe(config *StripeConfig) error {
	client := NewStripeClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[Stripe] = client
	
	return nil
}

// RegisterJDPay 注册京东支付客户端
func (f *PaymentFactory) RegisterJDPay(config *JDPayConfig) error {
	client, err := NewJDPayClient(config)
	if err != nil {
		return err
	}
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[JDPay] = client
	
	return nil
}

// RegisterHuaweiPay 注册华为支付客户端
func (f *PaymentFactory) RegisterHuaweiPay(config *HuaweiPayConfig) error {
	client := NewHuaweiPayClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[HuaweiPay] = client
	
	return nil
}

// RegisterBaiduPay 注册百度支付客户端
func (f *PaymentFactory) RegisterBaiduPay(config *BaiduPayConfig) error {
	client := NewBaiduPayClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[BaiduPay] = client
	
	return nil
}

// RegisterClient 注册自定义客户端
func (f *PaymentFactory) RegisterClient(provider PaymentProvider, client PaymentClient) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[provider] = client
}

// GetClient 获取支付客户端
func (f *PaymentFactory) GetClient(provider PaymentProvider) (PaymentClient, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	
	client, exists := f.clients[provider]
	if !exists {
		return nil, fmt.Errorf("未注册的支付提供商: %s", provider)
	}
	
	return client, nil
}

// GetSupportedProviders 获取支持的支付提供商列表
func (f *PaymentFactory) GetSupportedProviders() []PaymentProvider {
	f.mu.RLock()
	defer f.mu.RUnlock()
	
	providers := make([]PaymentProvider, 0, len(f.clients))
	for provider := range f.clients {
		providers = append(providers, provider)
	}
	
	return providers
}

// CreatePayment 创建支付
func (f *PaymentFactory) CreatePayment(provider PaymentProvider, req *PaymentRequest) (*PaymentResponse, error) {
	client, err := f.GetClient(provider)
	if err != nil {
		return nil, err
	}
	
	return client.CreatePayment(req)
}

// QueryPayment 查询支付状态
func (f *PaymentFactory) QueryPayment(provider PaymentProvider, orderID string) (*PaymentNotification, error) {
	client, err := f.GetClient(provider)
	if err != nil {
		return nil, err
	}
	
	return client.QueryPayment(orderID)
}

// RefundPayment 退款
func (f *PaymentFactory) RefundPayment(provider PaymentProvider, orderID string, amount int64, reason string) (*PaymentResponse, error) {
	client, err := f.GetClient(provider)
	if err != nil {
		return nil, err
	}
	
	return client.RefundPayment(orderID, amount, reason)
}

// VerifyNotification 验证支付通知
func (f *PaymentFactory) VerifyNotification(provider PaymentProvider, data map[string]string) (*PaymentNotification, error) {
	client, err := f.GetClient(provider)
	if err != nil {
		return nil, err
	}
	
	return client.VerifyNotification(data)
}

// PaymentManager 支付管理器
type PaymentManager struct {
	factory *PaymentFactory
	logger  PaymentLogger
}

// PaymentLogger 支付日志接口
type PaymentLogger interface {
	LogPayment(req *PaymentRequest, resp *PaymentResponse, err error)
	LogNotification(notification *PaymentNotification, err error)
	LogRefund(orderID string, amount int64, reason string, resp *PaymentResponse, err error)
}

// DefaultLogger 默认日志实现
type DefaultLogger struct{}

// LogPayment 记录支付日志
func (l *DefaultLogger) LogPayment(req *PaymentRequest, resp *PaymentResponse, err error) {
	if err != nil {
		fmt.Printf("支付失败: OrderID=%s, Error=%v\n", req.OrderID, err)
	} else {
		fmt.Printf("支付成功: OrderID=%s, PaymentID=%s\n", req.OrderID, resp.PaymentID)
	}
}

// LogNotification 记录通知日志
func (l *DefaultLogger) LogNotification(notification *PaymentNotification, err error) {
	if err != nil {
		fmt.Printf("通知验证失败: Error=%v\n", err)
	} else {
		fmt.Printf("通知验证成功: OrderID=%s, Status=%s\n", notification.OrderID, notification.Status)
	}
}

// LogRefund 记录退款日志
func (l *DefaultLogger) LogRefund(orderID string, amount int64, reason string, resp *PaymentResponse, err error) {
	if err != nil {
		fmt.Printf("退款失败: OrderID=%s, Amount=%d, Error=%v\n", orderID, amount, err)
	} else {
		fmt.Printf("退款成功: OrderID=%s, Amount=%d\n", orderID, amount)
	}
}

// NewPaymentManager 创建支付管理器
func NewPaymentManager() *PaymentManager {
	return &PaymentManager{
		factory: NewPaymentFactory(),
		logger:  &DefaultLogger{},
	}
}

// SetLogger 设置日志记录器
func (m *PaymentManager) SetLogger(logger PaymentLogger) {
	m.logger = logger
}

// GetFactory 获取支付工厂
func (m *PaymentManager) GetFactory() *PaymentFactory {
	return m.factory
}

// CreatePayment 创建支付（带日志）
func (m *PaymentManager) CreatePayment(provider PaymentProvider, req *PaymentRequest) (*PaymentResponse, error) {
	resp, err := m.factory.CreatePayment(provider, req)
	m.logger.LogPayment(req, resp, err)
	return resp, err
}

// QueryPayment 查询支付状态（带日志）
func (m *PaymentManager) QueryPayment(provider PaymentProvider, orderID string) (*PaymentNotification, error) {
	return m.factory.QueryPayment(provider, orderID)
}

// RefundPayment 退款（带日志）
func (m *PaymentManager) RefundPayment(provider PaymentProvider, orderID string, amount int64, reason string) (*PaymentResponse, error) {
	resp, err := m.factory.RefundPayment(provider, orderID, amount, reason)
	m.logger.LogRefund(orderID, amount, reason, resp, err)
	return resp, err
}

// VerifyNotification 验证支付通知（带日志）
func (m *PaymentManager) VerifyNotification(provider PaymentProvider, data map[string]string) (*PaymentNotification, error) {
	notification, err := m.factory.VerifyNotification(provider, data)
	m.logger.LogNotification(notification, err)
	return notification, err
}

// 全局默认支付管理器
var defaultManager = NewPaymentManager()

// 全局便捷函数

// RegisterAlipay 注册支付宝
func RegisterAlipay(config *AlipayConfig) error {
	return defaultManager.factory.RegisterAlipay(config)
}

// RegisterWechat 注册微信支付
func RegisterWechat(config *WechatConfig) error {
	return defaultManager.factory.RegisterWechat(config)
}

// RegisterPayPal 注册PayPal
func RegisterPayPal(config *PayPalConfig) error {
	return defaultManager.factory.RegisterPayPal(config)
}

// RegisterStripe 注册Stripe
func RegisterStripe(config *StripeConfig) error {
	return defaultManager.factory.RegisterStripe(config)
}

// RegisterJDPay 注册京东支付
func RegisterJDPay(config *JDPayConfig) error {
	return defaultManager.factory.RegisterJDPay(config)
}

// RegisterHuaweiPay 注册华为支付
func RegisterHuaweiPay(config *HuaweiPayConfig) error {
	return defaultManager.factory.RegisterHuaweiPay(config)
}

// RegisterBaiduPay 注册百度支付
func RegisterBaiduPay(config *BaiduPayConfig) error {
	return defaultManager.factory.RegisterBaiduPay(config)
}

// CreatePayment 创建支付
func CreatePayment(provider PaymentProvider, req *PaymentRequest) (*PaymentResponse, error) {
	return defaultManager.CreatePayment(provider, req)
}

// QueryPayment 查询支付状态
func QueryPayment(provider PaymentProvider, orderID string) (*PaymentNotification, error) {
	return defaultManager.QueryPayment(provider, orderID)
}

// RefundPayment 退款
func RefundPayment(provider PaymentProvider, orderID string, amount int64, reason string) (*PaymentResponse, error) {
	return defaultManager.RefundPayment(provider, orderID, amount, reason)
}

// VerifyNotification 验证支付通知
func VerifyNotification(provider PaymentProvider, data map[string]string) (*PaymentNotification, error) {
	return defaultManager.VerifyNotification(provider, data)
}

// GetSupportedProviders 获取支持的支付提供商
func GetSupportedProviders() []PaymentProvider {
	return defaultManager.factory.GetSupportedProviders()
}

// SetLogger 设置全局日志记录器
func SetLogger(logger PaymentLogger) {
	defaultManager.SetLogger(logger)
}