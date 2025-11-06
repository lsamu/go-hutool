package payutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// PayPalClient PayPal客户端
type PayPalClient struct {
	*BaseClient
	accessToken string
	tokenExpiry time.Time
}

// PayPalConfig PayPal配置
type PayPalConfig struct {
	ClientID     string `json:"client_id"`     // 客户端ID
	ClientSecret string `json:"client_secret"` // 客户端密钥
	Sandbox      bool   `json:"sandbox"`       // 是否沙箱环境
}

// PayPalTokenResponse 获取token响应
type PayPalTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// PayPalPayment PayPal支付请求
type PayPalPayment struct {
	Intent string `json:"intent"`
	Payer  struct {
		PaymentMethod string `json:"payment_method"`
	} `json:"payer"`
	Transactions []struct {
		Amount struct {
			Total    string `json:"total"`
			Currency string `json:"currency"`
		} `json:"amount"`
		Description string `json:"description"`
		Custom      string `json:"custom"`
		ItemList    struct {
			Items []struct {
				Name     string `json:"name"`
				Quantity string `json:"quantity"`
				Price    string `json:"price"`
				Currency string `json:"currency"`
			} `json:"items"`
		} `json:"item_list"`
	} `json:"transactions"`
	RedirectURLs struct {
		ReturnURL string `json:"return_url"`
		CancelURL string `json:"cancel_url"`
	} `json:"redirect_urls"`
}

// PayPalPaymentResponse PayPal支付响应
type PayPalPaymentResponse struct {
	ID    string `json:"id"`
	State string `json:"state"`
	Links []struct {
		Href   string `json:"href"`
		Rel    string `json:"rel"`
		Method string `json:"method"`
	} `json:"links"`
	CreateTime string `json:"create_time"`
	UpdateTime string `json:"update_time"`
}

// NewPayPalClient 创建PayPal客户端
func NewPayPalClient(config *PayPalConfig) *PayPalClient {
	baseConfig := &PaymentConfig{
		Provider:  PayPal,
		AppID:     config.ClientID,
		AppSecret: config.ClientSecret,
		Sandbox:   config.Sandbox,
	}
	
	return &PayPalClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// CreatePayment 创建支付
func (c *PayPalClient) CreatePayment(req *PaymentRequest) (*PaymentResponse, error) {
	// 获取访问令牌
	if err := c.ensureAccessToken(); err != nil {
		return nil, err
	}
	
	// 构建PayPal支付请求
	payment := &PayPalPayment{
		Intent: "sale",
	}
	payment.Payer.PaymentMethod = "paypal"
	
	// 设置交易信息
	transaction := struct {
		Amount struct {
			Total    string `json:"total"`
			Currency string `json:"currency"`
		} `json:"amount"`
		Description string `json:"description"`
		Custom      string `json:"custom"`
		ItemList    struct {
			Items []struct {
				Name     string `json:"name"`
				Quantity string `json:"quantity"`
				Price    string `json:"price"`
				Currency string `json:"currency"`
			} `json:"items"`
		} `json:"item_list"`
	}{}
	
	transaction.Amount.Total = fmt.Sprintf("%.2f", ParseAmount(req.Amount))
	transaction.Amount.Currency = string(req.Currency)
	transaction.Description = req.Description
	transaction.Custom = req.OrderID
	
	// 添加商品项
	item := struct {
		Name     string `json:"name"`
		Quantity string `json:"quantity"`
		Price    string `json:"price"`
		Currency string `json:"currency"`
	}{
		Name:     req.Subject,
		Quantity: "1",
		Price:    fmt.Sprintf("%.2f", ParseAmount(req.Amount)),
		Currency: string(req.Currency),
	}
	transaction.ItemList.Items = []struct {
		Name     string `json:"name"`
		Quantity string `json:"quantity"`
		Price    string `json:"price"`
		Currency string `json:"currency"`
	}{item}
	
	payment.Transactions = []struct {
		Amount struct {
			Total    string `json:"total"`
			Currency string `json:"currency"`
		} `json:"amount"`
		Description string `json:"description"`
		Custom      string `json:"custom"`
		ItemList    struct {
			Items []struct {
				Name     string `json:"name"`
				Quantity string `json:"quantity"`
				Price    string `json:"price"`
				Currency string `json:"currency"`
			} `json:"items"`
		} `json:"item_list"`
	}{transaction}
	
	// 设置重定向URL
	payment.RedirectURLs.ReturnURL = req.ReturnURL
	payment.RedirectURLs.CancelURL = req.ReturnURL
	
	// 发送请求
	response, err := c.createPayPalPayment(payment)
	if err != nil {
		return nil, err
	}
	
	// 查找approval_url
	var approvalURL string
	for _, link := range response.Links {
		if link.Rel == "approval_url" {
			approvalURL = link.Href
			break
		}
	}
	
	return &PaymentResponse{
		Success:    true,
		PaymentID:  response.ID,
		OrderID:    req.OrderID,
		PaymentURL: approvalURL,
	}, nil
}

// QueryPayment 查询支付状态
func (c *PayPalClient) QueryPayment(orderID string) (*PaymentNotification, error) {
	// PayPal需要通过payment_id查询，这里简化实现
	return nil, fmt.Errorf("PayPal查询需要payment_id")
}

// RefundPayment 退款
func (c *PayPalClient) RefundPayment(orderID string, amount int64, reason string) (*PaymentResponse, error) {
	// PayPal退款需要sale_id，这里简化实现
	return &PaymentResponse{
		Success: false,
		Error:   "PayPal退款需要sale_id",
	}, nil
}

// VerifyNotification 验证支付通知
func (c *PayPalClient) VerifyNotification(data map[string]string) (*PaymentNotification, error) {
	// PayPal使用IPN或Webhook，这里简化实现
	paymentID := data["payment_id"]
	if paymentID == "" {
		return nil, fmt.Errorf("缺少payment_id")
	}
	
	// 验证支付状态
	if err := c.ensureAccessToken(); err != nil {
		return nil, err
	}
	
	payment, err := c.getPayment(paymentID)
	if err != nil {
		return nil, err
	}
	
	status := c.parsePaymentState(payment.State)
	
	notification := &PaymentNotification{
		Provider:  PayPal,
		PaymentID: paymentID,
		Status:    status,
		RawData:   data,
	}
	
	// PayPal支付ID作为订单ID（简化实现）
	notification.OrderID = data["order_id"]
	if amountStr := data["amount"]; amountStr != "" {
		if amount, err := strconv.ParseFloat(amountStr, 64); err == nil {
			notification.Amount = FormatAmount(amount)
		}
	}
	
	return notification, nil
}

// ensureAccessToken 确保访问令牌有效
func (c *PayPalClient) ensureAccessToken() error {
	if c.accessToken != "" && time.Now().Before(c.tokenExpiry) {
		return nil
	}
	
	return c.getAccessToken()
}

// getAccessToken 获取访问令牌
func (c *PayPalClient) getAccessToken() error {
	url := c.getAPIURL("/v1/oauth2/token")
	
	data := "grant_type=client_credentials"
	
	req, err := http.NewRequest("POST", url, strings.NewReader(data))
	if err != nil {
		return err
	}
	
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(c.Config.AppID, c.Config.AppSecret)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	
	var tokenResp PayPalTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return err
	}
	
	c.accessToken = tokenResp.AccessToken
	c.tokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
	
	return nil
}

// createPayPalPayment 创建PayPal支付
func (c *PayPalClient) createPayPalPayment(payment *PayPalPayment) (*PayPalPaymentResponse, error) {
	url := c.getAPIURL("/v1/payments/payment")
	
	jsonData, err := json.Marshal(payment)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequest("POST", url, bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("PayPal API错误: %s", string(body))
	}
	
	var paymentResp PayPalPaymentResponse
	if err := json.Unmarshal(body, &paymentResp); err != nil {
		return nil, err
	}
	
	return &paymentResp, nil
}

// getPayment 获取支付信息
func (c *PayPalClient) getPayment(paymentID string) (*PayPalPaymentResponse, error) {
	url := c.getAPIURL("/v1/payments/payment/" + paymentID)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("PayPal API错误: %s", string(body))
	}
	
	var payment PayPalPaymentResponse
	if err := json.Unmarshal(body, &payment); err != nil {
		return nil, err
	}
	
	return &payment, nil
}

// parsePaymentState 解析支付状态
func (c *PayPalClient) parsePaymentState(state string) PaymentStatus {
	switch state {
	case "approved":
		return StatusPaid
	case "created":
		return StatusPending
	case "cancelled":
		return StatusCancelled
	case "failed":
		return StatusFailed
	default:
		return StatusPending
	}
}

// getAPIURL 获取API地址
func (c *PayPalClient) getAPIURL(path string) string {
	if c.Config.Sandbox {
		return "https://api.sandbox.paypal.com" + path
	}
	return "https://api.paypal.com" + path
}

// PayPalPaymentTransaction PayPal交易结构（用于解析响应）
type PayPalPaymentTransaction struct {
	Amount struct {
		Total    string `json:"total"`
		Currency string `json:"currency"`
	} `json:"amount"`
	Description string `json:"description"`
	Custom      string `json:"custom"`
}

// 为了支持解析完整的PayPal支付响应，需要扩展PayPalPaymentResponse
type PayPalPaymentResponseFull struct {
	PayPalPaymentResponse
	Transactions []PayPalPaymentTransaction `json:"transactions"`
}