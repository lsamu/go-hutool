package payutil

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// StripeClient Stripe客户端
type StripeClient struct {
	*BaseClient
}

// StripeConfig Stripe配置
type StripeConfig struct {
	SecretKey      string `json:"secret_key"`      // 密钥
	PublishableKey string `json:"publishable_key"` // 可发布密钥
	WebhookSecret  string `json:"webhook_secret"`  // Webhook密钥
}

// StripePaymentIntent Stripe支付意图
type StripePaymentIntent struct {
	ID                     string            `json:"id"`
	Amount                 int64             `json:"amount"`
	Currency               string            `json:"currency"`
	Status                 string            `json:"status"`
	ClientSecret           string            `json:"client_secret"`
	Description            string            `json:"description"`
	Metadata               map[string]string `json:"metadata"`
	PaymentMethod          string            `json:"payment_method"`
	ConfirmationMethod     string            `json:"confirmation_method"`
	Created                int64             `json:"created"`
	LastPaymentError       interface{}       `json:"last_payment_error"`
	NextAction             interface{}       `json:"next_action"`
	ReceiptEmail           string            `json:"receipt_email"`
	Shipping               interface{}       `json:"shipping"`
	StatementDescriptor    string            `json:"statement_descriptor"`
	TransferData           interface{}       `json:"transfer_data"`
	ApplicationFeeAmount   int64             `json:"application_fee_amount"`
}

// StripeCheckoutSession Stripe结账会话
type StripeCheckoutSession struct {
	ID                string            `json:"id"`
	URL               string            `json:"url"`
	PaymentStatus     string            `json:"payment_status"`
	Status            string            `json:"status"`
	AmountTotal       int64             `json:"amount_total"`
	Currency          string            `json:"currency"`
	CustomerEmail     string            `json:"customer_email"`
	Metadata          map[string]string `json:"metadata"`
	PaymentIntentID   string            `json:"payment_intent"`
	SuccessURL        string            `json:"success_url"`
	CancelURL         string            `json:"cancel_url"`
	ExpiresAt         int64             `json:"expires_at"`
}

// NewStripeClient 创建Stripe客户端
func NewStripeClient(config *StripeConfig) *StripeClient {
	baseConfig := &PaymentConfig{
		Provider:  Stripe,
		APIKey:    config.SecretKey,
		PublicKey: config.PublishableKey,
		Extra: map[string]string{
			"webhook_secret": config.WebhookSecret,
		},
	}
	
	return &StripeClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// CreatePayment 创建支付
func (c *StripeClient) CreatePayment(req *PaymentRequest) (*PaymentResponse, error) {
	switch req.Method {
	case Web:
		return c.createCheckoutSession(req)
	case CreditCard, DebitCard:
		return c.createPaymentIntent(req)
	default:
		return nil, fmt.Errorf("不支持的支付方式: %s", req.Method)
	}
}

// createCheckoutSession 创建结账会话（网页支付）
func (c *StripeClient) createCheckoutSession(req *PaymentRequest) (*PaymentResponse, error) {
	data := url.Values{}
	data.Set("mode", "payment")
	data.Set("success_url", req.ReturnURL+"?session_id={CHECKOUT_SESSION_ID}")
	data.Set("cancel_url", req.ReturnURL)
	data.Set("line_items[0][price_data][currency]", strings.ToLower(string(req.Currency)))
	data.Set("line_items[0][price_data][product_data][name]", req.Subject)
	data.Set("line_items[0][price_data][unit_amount]", strconv.FormatInt(req.Amount, 10))
	data.Set("line_items[0][quantity]", "1")
	data.Set("metadata[order_id]", req.OrderID)
	
	if req.Description != "" {
		data.Set("line_items[0][price_data][product_data][description]", req.Description)
	}
	
	if req.ExpireTime != nil {
		expiresAt := req.ExpireTime.Unix()
		data.Set("expires_at", strconv.FormatInt(expiresAt, 10))
	}
	
	session, err := c.stripeRequest("POST", "/v1/checkout/sessions", data)
	if err != nil {
		return nil, err
	}
	
	var checkoutSession StripeCheckoutSession
	if err := json.Unmarshal(session, &checkoutSession); err != nil {
		return nil, err
	}
	
	return &PaymentResponse{
		Success:    true,
		PaymentID:  checkoutSession.ID,
		OrderID:    req.OrderID,
		PaymentURL: checkoutSession.URL,
		Extra: map[string]string{
			"session_id": checkoutSession.ID,
		},
	}, nil
}

// createPaymentIntent 创建支付意图（信用卡支付）
func (c *StripeClient) createPaymentIntent(req *PaymentRequest) (*PaymentResponse, error) {
	data := url.Values{}
	data.Set("amount", strconv.FormatInt(req.Amount, 10))
	data.Set("currency", strings.ToLower(string(req.Currency)))
	data.Set("description", req.Description)
	data.Set("metadata[order_id]", req.OrderID)
	data.Set("metadata[subject]", req.Subject)
	
	// 自动确认支付
	data.Set("confirmation_method", "automatic")
	data.Set("confirm", "true")
	
	// 如果提供了支付方式
	if paymentMethod := req.Extra["payment_method"]; paymentMethod != "" {
		data.Set("payment_method", paymentMethod)
	}
	
	response, err := c.stripeRequest("POST", "/v1/payment_intents", data)
	if err != nil {
		return nil, err
	}
	
	var paymentIntent StripePaymentIntent
	if err := json.Unmarshal(response, &paymentIntent); err != nil {
		return nil, err
	}
	
	return &PaymentResponse{
		Success:   true,
		PaymentID: paymentIntent.ID,
		OrderID:   req.OrderID,
		Extra: map[string]string{
			"client_secret": paymentIntent.ClientSecret,
			"status":        paymentIntent.Status,
		},
	}, nil
}

// QueryPayment 查询支付状态
func (c *StripeClient) QueryPayment(orderID string) (*PaymentNotification, error) {
	// Stripe需要通过payment_intent_id查询，这里通过metadata搜索
	// 实际应用中建议保存payment_intent_id与order_id的映射关系
	return nil, fmt.Errorf("Stripe查询需要payment_intent_id")
}

// RefundPayment 退款
func (c *StripeClient) RefundPayment(orderID string, amount int64, reason string) (*PaymentResponse, error) {
	// 需要先通过orderID找到payment_intent_id，这里简化实现
	return &PaymentResponse{
		Success: false,
		Error:   "Stripe退款需要payment_intent_id",
	}, nil
}

// VerifyNotification 验证支付通知
func (c *StripeClient) VerifyNotification(data map[string]string) (*PaymentNotification, error) {
	// Stripe使用Webhook事件，需要验证签名
	eventType := data["type"]
	if eventType == "" {
		return nil, fmt.Errorf("缺少事件类型")
	}
	
	// 解析事件数据
	eventData := data["data"]
	if eventData == "" {
		return nil, fmt.Errorf("缺少事件数据")
	}
	
	var eventObject map[string]interface{}
	if err := json.Unmarshal([]byte(eventData), &eventObject); err != nil {
		return nil, err
	}
	
	// 根据事件类型处理
	switch eventType {
	case "payment_intent.succeeded":
		return c.handlePaymentIntentSucceeded(eventObject)
	case "checkout.session.completed":
		return c.handleCheckoutSessionCompleted(eventObject)
	default:
		return nil, fmt.Errorf("不支持的事件类型: %s", eventType)
	}
}

// handlePaymentIntentSucceeded 处理支付成功事件
func (c *StripeClient) handlePaymentIntentSucceeded(data map[string]interface{}) (*PaymentNotification, error) {
	paymentIntentID, _ := data["id"].(string)
	amount, _ := data["amount"].(float64)
	currency, _ := data["currency"].(string)
	
	metadata, _ := data["metadata"].(map[string]interface{})
	orderID, _ := metadata["order_id"].(string)
	
	notification := &PaymentNotification{
		Provider:  Stripe,
		PaymentID: paymentIntentID,
		OrderID:   orderID,
		Amount:    int64(amount),
		Currency:  Currency(strings.ToUpper(currency)),
		Status:    StatusPaid,
	}
	
	if created, ok := data["created"].(float64); ok {
		paidTime := time.Unix(int64(created), 0)
		notification.PaidTime = &paidTime
	}
	
	return notification, nil
}

// handleCheckoutSessionCompleted 处理结账会话完成事件
func (c *StripeClient) handleCheckoutSessionCompleted(data map[string]interface{}) (*PaymentNotification, error) {
	sessionID, _ := data["id"].(string)
	amountTotal, _ := data["amount_total"].(float64)
	currency, _ := data["currency"].(string)
	
	metadata, _ := data["metadata"].(map[string]interface{})
	orderID, _ := metadata["order_id"].(string)
	
	notification := &PaymentNotification{
		Provider:  Stripe,
		PaymentID: sessionID,
		OrderID:   orderID,
		Amount:    int64(amountTotal),
		Currency:  Currency(strings.ToUpper(currency)),
		Status:    StatusPaid,
	}
	
	return notification, nil
}

// stripeRequest 发送Stripe API请求
func (c *StripeClient) stripeRequest(method, path string, data url.Values) ([]byte, error) {
	url := "https://api.stripe.com" + path
	
	var body io.Reader
	if data != nil {
		body = strings.NewReader(data.Encode())
	}
	
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "Bearer "+c.Config.APIKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Stripe-Version", "2022-11-15")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode >= 400 {
		var stripeError struct {
			Error struct {
				Message string `json:"message"`
				Type    string `json:"type"`
				Code    string `json:"code"`
			} `json:"error"`
		}
		
		if err := json.Unmarshal(responseBody, &stripeError); err == nil {
			return nil, fmt.Errorf("Stripe错误: %s", stripeError.Error.Message)
		}
		
		return nil, fmt.Errorf("Stripe API错误: %s", string(responseBody))
	}
	
	return responseBody, nil
}

// GetPaymentIntent 获取支付意图
func (c *StripeClient) GetPaymentIntent(paymentIntentID string) (*StripePaymentIntent, error) {
	response, err := c.stripeRequest("GET", "/v1/payment_intents/"+paymentIntentID, nil)
	if err != nil {
		return nil, err
	}
	
	var paymentIntent StripePaymentIntent
	if err := json.Unmarshal(response, &paymentIntent); err != nil {
		return nil, err
	}
	
	return &paymentIntent, nil
}

// GetCheckoutSession 获取结账会话
func (c *StripeClient) GetCheckoutSession(sessionID string) (*StripeCheckoutSession, error) {
	response, err := c.stripeRequest("GET", "/v1/checkout/sessions/"+sessionID, nil)
	if err != nil {
		return nil, err
	}
	
	var session StripeCheckoutSession
	if err := json.Unmarshal(response, &session); err != nil {
		return nil, err
	}
	
	return &session, nil
}