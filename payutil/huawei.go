package payutil

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// HuaweiPayClient 华为支付客户端
type HuaweiPayClient struct {
	*BaseClient
}

// HuaweiPayConfig 华为支付配置
type HuaweiPayConfig struct {
	AppID     string `json:"app_id"`     // 应用ID
	AppSecret string `json:"app_secret"` // 应用密钥
	MerchantID string `json:"merchant_id"` // 商户ID
	Sandbox   bool   `json:"sandbox"`    // 是否沙箱环境
}

// HuaweiPayRequest 华为支付请求
type HuaweiPayRequest struct {
	RequestID       string `json:"requestId"`       // 请求ID
	MerchantID      string `json:"merchantId"`      // 商户ID
	MerchantName    string `json:"merchantName"`    // 商户名称
	ProductName     string `json:"productName"`     // 商品名称
	ProductDesc     string `json:"productDesc"`     // 商品描述
	Amount          string `json:"amount"`          // 金额
	Currency        string `json:"currency"`        // 货币
	Country         string `json:"country"`         // 国家
	UrlVer          string `json:"urlVer"`          // URL版本
	ReturnUrl       string `json:"returnUrl"`       // 返回URL
	NotifyUrl       string `json:"notifyUrl"`       // 通知URL
	ExpireTime      string `json:"expireTime"`      // 过期时间
	Sign            string `json:"sign"`            // 签名
	SignType        string `json:"signType"`        // 签名类型
	Timestamp       string `json:"timestamp"`       // 时间戳
}

// HuaweiPayResponse 华为支付响应
type HuaweiPayResponse struct {
	ReturnCode    string `json:"returnCode"`    // 返回码
	ReturnDesc    string `json:"returnDesc"`    // 返回描述
	RequestID     string `json:"requestId"`     // 请求ID
	MerchantID    string `json:"merchantId"`    // 商户ID
	OrderID       string `json:"orderId"`       // 华为订单ID
	PaymentURL    string `json:"paymentUrl"`    // 支付URL
	QRCode        string `json:"qrCode"`        // 二维码
	Status        string `json:"status"`        // 状态
	Amount        string `json:"amount"`        // 金额
	Currency      string `json:"currency"`      // 货币
	PayTime       string `json:"payTime"`       // 支付时间
	Sign          string `json:"sign"`          // 签名
}

// HuaweiAccessTokenResponse 华为访问令牌响应
type HuaweiAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

// NewHuaweiPayClient 创建华为支付客户端
func NewHuaweiPayClient(config *HuaweiPayConfig) *HuaweiPayClient {
	baseConfig := &PaymentConfig{
		Provider:   HuaweiPay,
		AppID:      config.AppID,
		AppSecret:  config.AppSecret,
		MerchantID: config.MerchantID,
		Sandbox:    config.Sandbox,
	}
	
	return &HuaweiPayClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// CreatePayment 创建支付
func (c *HuaweiPayClient) CreatePayment(req *PaymentRequest) (*PaymentResponse, error) {
	switch req.Method {
	case QRCode:
		return c.createQRCodePayment(req)
	case H5:
		return c.createH5Payment(req)
	case Web:
		return c.createWebPayment(req)
	default:
		return nil, fmt.Errorf("不支持的支付方式: %s", req.Method)
	}
}

// createQRCodePayment 创建扫码支付
func (c *HuaweiPayClient) createQRCodePayment(req *PaymentRequest) (*PaymentResponse, error) {
	huaweiReq := &HuaweiPayRequest{
		RequestID:    req.OrderID,
		MerchantID:   c.Config.MerchantID,
		MerchantName: "商户名称",
		ProductName:  req.Subject,
		ProductDesc:  req.Description,
		Amount:       fmt.Sprintf("%.2f", ParseAmount(req.Amount)),
		Currency:     string(req.Currency),
		Country:      "CN",
		UrlVer:       "2",
		NotifyUrl:    req.NotifyURL,
		SignType:     "RSA",
		Timestamp:    strconv.FormatInt(time.Now().Unix(), 10),
	}
	
	if req.ExpireTime != nil {
		huaweiReq.ExpireTime = strconv.FormatInt(req.ExpireTime.Unix(), 10)
	}
	
	// 签名
	sign, err := c.sign(huaweiReq)
	if err != nil {
		return nil, err
	}
	huaweiReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/pay/v3/qrcodepay", huaweiReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "0000" {
		return nil, fmt.Errorf("华为支付错误: %s", response.ReturnDesc)
	}
	
	return &PaymentResponse{
		Success:   true,
		PaymentID: response.OrderID,
		OrderID:   req.OrderID,
		QRCodeURL: response.QRCode,
	}, nil
}

// createH5Payment 创建H5支付
func (c *HuaweiPayClient) createH5Payment(req *PaymentRequest) (*PaymentResponse, error) {
	huaweiReq := &HuaweiPayRequest{
		RequestID:    req.OrderID,
		MerchantID:   c.Config.MerchantID,
		MerchantName: "商户名称",
		ProductName:  req.Subject,
		ProductDesc:  req.Description,
		Amount:       fmt.Sprintf("%.2f", ParseAmount(req.Amount)),
		Currency:     string(req.Currency),
		Country:      "CN",
		UrlVer:       "2",
		ReturnUrl:    req.ReturnURL,
		NotifyUrl:    req.NotifyURL,
		SignType:     "RSA",
		Timestamp:    strconv.FormatInt(time.Now().Unix(), 10),
	}
	
	// 签名
	sign, err := c.sign(huaweiReq)
	if err != nil {
		return nil, err
	}
	huaweiReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/pay/v3/h5pay", huaweiReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "0000" {
		return nil, fmt.Errorf("华为支付错误: %s", response.ReturnDesc)
	}
	
	return &PaymentResponse{
		Success:    true,
		PaymentID:  response.OrderID,
		OrderID:    req.OrderID,
		PaymentURL: response.PaymentURL,
	}, nil
}

// createWebPayment 创建网页支付
func (c *HuaweiPayClient) createWebPayment(req *PaymentRequest) (*PaymentResponse, error) {
	return c.createH5Payment(req) // 网页支付与H5支付类似
}

// QueryPayment 查询支付状态
func (c *HuaweiPayClient) QueryPayment(orderID string) (*PaymentNotification, error) {
	huaweiReq := &HuaweiPayRequest{
		RequestID:  orderID,
		MerchantID: c.Config.MerchantID,
		SignType:   "RSA",
		Timestamp:  strconv.FormatInt(time.Now().Unix(), 10),
	}
	
	// 签名
	sign, err := c.sign(huaweiReq)
	if err != nil {
		return nil, err
	}
	huaweiReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/pay/v3/query", huaweiReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "0000" {
		return nil, fmt.Errorf("查询失败: %s", response.ReturnDesc)
	}
	
	status := c.parsePaymentStatus(response.Status)
	
	notification := &PaymentNotification{
		Provider:  HuaweiPay,
		OrderID:   orderID,
		PaymentID: response.OrderID,
		Status:    status,
		TradeNo:   response.OrderID,
	}
	
	if response.Amount != "" {
		if amount, err := strconv.ParseFloat(response.Amount, 64); err == nil {
			notification.Amount = FormatAmount(amount)
		}
	}
	
	if response.PayTime != "" {
		if payTime, err := time.Parse("20060102150405", response.PayTime); err == nil {
			notification.PaidTime = &payTime
		}
	}
	
	return notification, nil
}

// RefundPayment 退款
func (c *HuaweiPayClient) RefundPayment(orderID string, amount int64, reason string) (*PaymentResponse, error) {
	huaweiReq := &HuaweiPayRequest{
		RequestID:   fmt.Sprintf("%s_refund_%d", orderID, time.Now().Unix()),
		MerchantID:  c.Config.MerchantID,
		Amount:      fmt.Sprintf("%.2f", ParseAmount(amount)),
		Currency:    "CNY",
		ProductDesc: reason,
		SignType:    "RSA",
		Timestamp:   strconv.FormatInt(time.Now().Unix(), 10),
	}
	
	// 签名
	sign, err := c.sign(huaweiReq)
	if err != nil {
		return nil, err
	}
	huaweiReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/pay/v3/refund", huaweiReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "0000" {
		return nil, fmt.Errorf("退款失败: %s", response.ReturnDesc)
	}
	
	return &PaymentResponse{
		Success: true,
		OrderID: orderID,
		Extra: map[string]string{
			"refund_amount": response.Amount,
		},
	}, nil
}

// VerifyNotification 验证支付通知
func (c *HuaweiPayClient) VerifyNotification(data map[string]string) (*PaymentNotification, error) {
	// 验证签名
	if !c.verifySign(data) {
		return nil, fmt.Errorf("签名验证失败")
	}
	
	if data["returnCode"] != "0000" {
		return nil, fmt.Errorf("支付失败: %s", data["returnDesc"])
	}
	
	status := c.parsePaymentStatus(data["status"])
	
	notification := &PaymentNotification{
		Provider:  HuaweiPay,
		OrderID:   data["requestId"],
		PaymentID: data["orderId"],
		TradeNo:   data["orderId"],
		Status:    status,
		RawData:   data,
	}
	
	if amount := data["amount"]; amount != "" {
		if amt, err := strconv.ParseFloat(amount, 64); err == nil {
			notification.Amount = FormatAmount(amt)
		}
	}
	
	if payTime := data["payTime"]; payTime != "" {
		if paidTime, err := time.Parse("20060102150405", payTime); err == nil {
			notification.PaidTime = &paidTime
		}
	}
	
	return notification, nil
}

// request 发送API请求
func (c *HuaweiPayClient) request(path string, req *HuaweiPayRequest) (*HuaweiPayResponse, error) {
	apiURL := c.getAPIURL(path)
	
	// 序列化请求
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	
	// 发送HTTP请求
	httpReq, err := http.NewRequest("POST", apiURL, bytes.NewReader(jsonData))
	if err != nil {
		return nil, err
	}
	
	httpReq.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	// 解析响应
	var response HuaweiPayResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	
	return &response, nil
}

// sign 签名
func (c *HuaweiPayClient) sign(req *HuaweiPayRequest) (string, error) {
	// 构建签名字符串
	signStr := c.buildSignString(req)
	
	// HMAC-SHA256签名
	h := hmac.New(sha256.New, []byte(c.Config.AppSecret))
	h.Write([]byte(signStr))
	signature := h.Sum(nil)
	
	return base64.StdEncoding.EncodeToString(signature), nil
}

// verifySign 验证签名
func (c *HuaweiPayClient) verifySign(data map[string]string) bool {
	sign := data["sign"]
	if sign == "" {
		return false
	}
	
	// 构建签名字符串
	signStr := c.buildSignStringFromMap(data)
	
	// HMAC-SHA256签名
	h := hmac.New(sha256.New, []byte(c.Config.AppSecret))
	h.Write([]byte(signStr))
	expectedSignature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	
	return sign == expectedSignature
}

// buildSignString 构建签名字符串
func (c *HuaweiPayClient) buildSignString(req *HuaweiPayRequest) string {
	params := make(map[string]string)
	
	if req.RequestID != "" {
		params["requestId"] = req.RequestID
	}
	if req.MerchantID != "" {
		params["merchantId"] = req.MerchantID
	}
	if req.MerchantName != "" {
		params["merchantName"] = req.MerchantName
	}
	if req.ProductName != "" {
		params["productName"] = req.ProductName
	}
	if req.ProductDesc != "" {
		params["productDesc"] = req.ProductDesc
	}
	if req.Amount != "" {
		params["amount"] = req.Amount
	}
	if req.Currency != "" {
		params["currency"] = req.Currency
	}
	if req.Country != "" {
		params["country"] = req.Country
	}
	if req.UrlVer != "" {
		params["urlVer"] = req.UrlVer
	}
	if req.ReturnUrl != "" {
		params["returnUrl"] = req.ReturnUrl
	}
	if req.NotifyUrl != "" {
		params["notifyUrl"] = req.NotifyUrl
	}
	if req.ExpireTime != "" {
		params["expireTime"] = req.ExpireTime
	}
	if req.SignType != "" {
		params["signType"] = req.SignType
	}
	if req.Timestamp != "" {
		params["timestamp"] = req.Timestamp
	}
	
	return c.buildSignStringFromMap(params)
}

// buildSignStringFromMap 从map构建签名字符串
func (c *HuaweiPayClient) buildSignStringFromMap(params map[string]string) string {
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
		parts = append(parts, fmt.Sprintf("%s=%s", k, url.QueryEscape(params[k])))
	}
	
	return strings.Join(parts, "&")
}

// parsePaymentStatus 解析支付状态
func (c *HuaweiPayClient) parsePaymentStatus(status string) PaymentStatus {
	switch status {
	case "0": // 支付成功
		return StatusPaid
	case "1": // 待支付
		return StatusPending
	case "2": // 支付失败
		return StatusFailed
	case "3": // 已取消
		return StatusCancelled
	case "4": // 已退款
		return StatusRefunded
	default:
		return StatusPending
	}
}

// getAPIURL 获取API地址
func (c *HuaweiPayClient) getAPIURL(path string) string {
	if c.Config.Sandbox {
		return "https://pay-drcn.hicloud.com" + path
	}
	return "https://pay.hicloud.com" + path
}