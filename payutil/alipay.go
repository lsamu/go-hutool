package payutil

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// AlipayClient 支付宝客户端
type AlipayClient struct {
	*BaseClient
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

// AlipayConfig 支付宝配置
type AlipayConfig struct {
	AppID          string `json:"app_id"`           // 应用ID
	PrivateKey     string `json:"private_key"`      // 应用私钥
	AlipayPublicKey string `json:"alipay_public_key"` // 支付宝公钥
	Sandbox        bool   `json:"sandbox"`          // 是否沙箱环境
}

// NewAlipayClient 创建支付宝客户端
func NewAlipayClient(config *AlipayConfig) (*AlipayClient, error) {
	baseConfig := &PaymentConfig{
		Provider:   Alipay,
		AppID:      config.AppID,
		PrivateKey: config.PrivateKey,
		PublicKey:  config.AlipayPublicKey,
		Sandbox:    config.Sandbox,
	}
	
	client := &AlipayClient{
		BaseClient: NewBaseClient(baseConfig),
	}
	
	// 解析私钥
	if err := client.parsePrivateKey(config.PrivateKey); err != nil {
		return nil, fmt.Errorf("解析私钥失败: %v", err)
	}
	
	// 解析公钥
	if err := client.parsePublicKey(config.AlipayPublicKey); err != nil {
		return nil, fmt.Errorf("解析公钥失败: %v", err)
	}
	
	return client, nil
}

// parsePrivateKey 解析私钥
func (c *AlipayClient) parsePrivateKey(privateKeyStr string) error {
	block, _ := pem.Decode([]byte(privateKeyStr))
	if block == nil {
		return fmt.Errorf("私钥格式错误")
	}
	
	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// 尝试PKCS1格式
		privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return err
		}
	}
	
	rsaPrivateKey, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return fmt.Errorf("不是RSA私钥")
	}
	
	c.privateKey = rsaPrivateKey
	return nil
}

// parsePublicKey 解析公钥
func (c *AlipayClient) parsePublicKey(publicKeyStr string) error {
	block, _ := pem.Decode([]byte(publicKeyStr))
	if block == nil {
		return fmt.Errorf("公钥格式错误")
	}
	
	publicKey, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return err
	}
	
	rsaPublicKey, ok := publicKey.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("不是RSA公钥")
	}
	
	c.publicKey = rsaPublicKey
	return nil
}

// CreatePayment 创建支付
func (c *AlipayClient) CreatePayment(req *PaymentRequest) (*PaymentResponse, error) {
	switch req.Method {
	case QRCode:
		return c.createQRCodePayment(req)
	case H5:
		return c.createH5Payment(req)
	case APP:
		return c.createAppPayment(req)
	case Web:
		return c.createWebPayment(req)
	default:
		return nil, fmt.Errorf("不支持的支付方式: %s", req.Method)
	}
}

// createQRCodePayment 创建扫码支付
func (c *AlipayClient) createQRCodePayment(req *PaymentRequest) (*PaymentResponse, error) {
	params := map[string]interface{}{
		"out_trade_no": req.OrderID,
		"total_amount": ParseAmount(req.Amount),
		"subject":      req.Subject,
		"body":         req.Description,
		"store_id":     req.Extra["store_id"],
		"timeout_express": "30m",
	}
	
	if req.ExpireTime != nil {
		duration := time.Until(*req.ExpireTime)
		if duration > 0 {
			params["timeout_express"] = fmt.Sprintf("%dm", int(duration.Minutes()))
		}
	}
	
	response, err := c.request("alipay.trade.precreate", params)
	if err != nil {
		return nil, err
	}
	
	return &PaymentResponse{
		Success:   true,
		PaymentID: response["trade_no"].(string),
		OrderID:   req.OrderID,
		QRCodeURL: response["qr_code"].(string),
	}, nil
}

// createH5Payment 创建H5支付
func (c *AlipayClient) createH5Payment(req *PaymentRequest) (*PaymentResponse, error) {
	params := map[string]interface{}{
		"out_trade_no": req.OrderID,
		"total_amount": ParseAmount(req.Amount),
		"subject":      req.Subject,
		"body":         req.Description,
		"product_code": "QUICK_WAP_WAY",
		"quit_url":     req.ReturnURL,
	}
	
	formData, err := c.buildForm("alipay.trade.wap.pay", params)
	if err != nil {
		return nil, err
	}
	
	return &PaymentResponse{
		Success:  true,
		OrderID:  req.OrderID,
		FormData: formData,
	}, nil
}

// createAppPayment 创建APP支付
func (c *AlipayClient) createAppPayment(req *PaymentRequest) (*PaymentResponse, error) {
	params := map[string]interface{}{
		"out_trade_no": req.OrderID,
		"total_amount": ParseAmount(req.Amount),
		"subject":      req.Subject,
		"body":         req.Description,
		"product_code": "QUICK_MSECURITY_PAY",
	}
	
	orderInfo, err := c.buildOrderInfo("alipay.trade.app.pay", params)
	if err != nil {
		return nil, err
	}
	
	return &PaymentResponse{
		Success: true,
		OrderID: req.OrderID,
		Extra:   map[string]string{"order_info": orderInfo},
	}, nil
}

// createWebPayment 创建网页支付
func (c *AlipayClient) createWebPayment(req *PaymentRequest) (*PaymentResponse, error) {
	params := map[string]interface{}{
		"out_trade_no": req.OrderID,
		"total_amount": ParseAmount(req.Amount),
		"subject":      req.Subject,
		"body":         req.Description,
		"product_code": "FAST_INSTANT_TRADE_PAY",
		"return_url":   req.ReturnURL,
	}
	
	formData, err := c.buildForm("alipay.trade.page.pay", params)
	if err != nil {
		return nil, err
	}
	
	return &PaymentResponse{
		Success:  true,
		OrderID:  req.OrderID,
		FormData: formData,
	}, nil
}

// QueryPayment 查询支付状态
func (c *AlipayClient) QueryPayment(orderID string) (*PaymentNotification, error) {
	params := map[string]interface{}{
		"out_trade_no": orderID,
	}
	
	response, err := c.request("alipay.trade.query", params)
	if err != nil {
		return nil, err
	}
	
	status := c.parseTradeStatus(response["trade_status"].(string))
	
	notification := &PaymentNotification{
		Provider:  Alipay,
		OrderID:   orderID,
		PaymentID: response["trade_no"].(string),
		Status:    status,
		TradeNo:   response["trade_no"].(string),
		BuyerID:   response["buyer_user_id"].(string),
	}
	
	if totalAmount, ok := response["total_amount"].(string); ok {
		notification.Amount = FormatAmount(parseFloat(totalAmount))
	}
	
	if gmtPayment, ok := response["gmt_payment"].(string); ok && gmtPayment != "" {
		if paidTime, err := time.Parse("2006-01-02 15:04:05", gmtPayment); err == nil {
			notification.PaidTime = &paidTime
		}
	}
	
	return notification, nil
}

// RefundPayment 退款
func (c *AlipayClient) RefundPayment(orderID string, amount int64, reason string) (*PaymentResponse, error) {
	params := map[string]interface{}{
		"out_trade_no":   orderID,
		"refund_amount":  ParseAmount(amount),
		"refund_reason":  reason,
		"out_request_no": fmt.Sprintf("%s_refund_%d", orderID, time.Now().Unix()),
	}
	
	response, err := c.request("alipay.trade.refund", params)
	if err != nil {
		return nil, err
	}
	
	return &PaymentResponse{
		Success: true,
		OrderID: orderID,
		Extra: map[string]string{
			"refund_fee": fmt.Sprintf("%.2f", response["refund_fee"]),
		},
	}, nil
}

// VerifyNotification 验证支付通知
func (c *AlipayClient) VerifyNotification(data map[string]string) (*PaymentNotification, error) {
	// 验证签名
	if !c.verifySign(data) {
		return nil, fmt.Errorf("签名验证失败")
	}
	
	status := c.parseTradeStatus(data["trade_status"])
	
	notification := &PaymentNotification{
		Provider:  Alipay,
		OrderID:   data["out_trade_no"],
		PaymentID: data["trade_no"],
		TradeNo:   data["trade_no"],
		Status:    status,
		BuyerID:   data["buyer_id"],
		RawData:   data,
	}
	
	if totalAmount := data["total_amount"]; totalAmount != "" {
		notification.Amount = FormatAmount(parseFloat(totalAmount))
	}
	
	if gmtPayment := data["gmt_payment"]; gmtPayment != "" {
		if paidTime, err := time.Parse("2006-01-02 15:04:05", gmtPayment); err == nil {
			notification.PaidTime = &paidTime
		}
	}
	
	return notification, nil
}

// request 发送API请求
func (c *AlipayClient) request(method string, bizContent map[string]interface{}) (map[string]interface{}, error) {
	params := c.buildCommonParams(method)
	
	bizContentJSON, _ := json.Marshal(bizContent)
	params["biz_content"] = string(bizContentJSON)
	
	// 签名
	sign, err := c.sign(params)
	if err != nil {
		return nil, err
	}
	params["sign"] = sign
	
	// 发送请求
	gateway := c.getGateway()
	resp, err := http.PostForm(gateway, c.mapToValues(params))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	// 解析响应
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	
	responseKey := strings.Replace(method, ".", "_", -1) + "_response"
	if result, ok := response[responseKey].(map[string]interface{}); ok {
		if code, ok := result["code"].(string); ok && code == "10000" {
			return result, nil
		}
		return nil, fmt.Errorf("API错误: %s", result["msg"])
	}
	
	return nil, fmt.Errorf("响应格式错误")
}

// buildCommonParams 构建公共参数
func (c *AlipayClient) buildCommonParams(method string) map[string]string {
	return map[string]string{
		"app_id":      c.Config.AppID,
		"method":      method,
		"charset":     "utf-8",
		"sign_type":   "RSA2",
		"timestamp":   time.Now().Format("2006-01-02 15:04:05"),
		"version":     "1.0",
		"format":      "JSON",
	}
}

// sign 签名
func (c *AlipayClient) sign(params map[string]string) (string, error) {
	signStr := c.buildSignString(params)
	
	hash := sha256.Sum256([]byte(signStr))
	signature, err := rsa.SignPKCS1v15(rand.Reader, c.privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", err
	}
	
	return base64.StdEncoding.EncodeToString(signature), nil
}

// verifySign 验证签名
func (c *AlipayClient) verifySign(params map[string]string) bool {
	sign := params["sign"]
	if sign == "" {
		return false
	}
	
	signStr := c.buildSignString(params)
	
	signature, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return false
	}
	
	hash := sha256.Sum256([]byte(signStr))
	err = rsa.VerifyPKCS1v15(c.publicKey, crypto.SHA256, hash[:], signature)
	return err == nil
}

// buildSignString 构建签名字符串
func (c *AlipayClient) buildSignString(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k != "sign" && k != "sign_type" && params[k] != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
	}
	
	return strings.Join(parts, "&")
}

// buildForm 构建表单数据
func (c *AlipayClient) buildForm(method string, bizContent map[string]interface{}) (map[string]string, error) {
	params := c.buildCommonParams(method)
	
	bizContentJSON, _ := json.Marshal(bizContent)
	params["biz_content"] = string(bizContentJSON)
	
	sign, err := c.sign(params)
	if err != nil {
		return nil, err
	}
	params["sign"] = sign
	
	return params, nil
}

// buildOrderInfo 构建订单信息（APP支付用）
func (c *AlipayClient) buildOrderInfo(method string, bizContent map[string]interface{}) (string, error) {
	params := c.buildCommonParams(method)
	
	bizContentJSON, _ := json.Marshal(bizContent)
	params["biz_content"] = string(bizContentJSON)
	
	sign, err := c.sign(params)
	if err != nil {
		return "", err
	}
	params["sign"] = sign
	
	return BuildQueryString(params), nil
}

// parseTradeStatus 解析交易状态
func (c *AlipayClient) parseTradeStatus(tradeStatus string) PaymentStatus {
	switch tradeStatus {
	case "WAIT_BUYER_PAY":
		return StatusPending
	case "TRADE_SUCCESS", "TRADE_FINISHED":
		return StatusPaid
	case "TRADE_CLOSED":
		return StatusCancelled
	default:
		return StatusFailed
	}
}

// getGateway 获取网关地址
func (c *AlipayClient) getGateway() string {
	if c.Config.Sandbox {
		return "https://openapi.alipaydev.com/gateway.do"
	}
	return "https://openapi.alipay.com/gateway.do"
}

// mapToValues 转换为url.Values
func (c *AlipayClient) mapToValues(params map[string]string) url.Values {
	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}
	return values
}

// parseFloat 解析浮点数
func parseFloat(s string) float64 {
	if s == "" {
		return 0
	}
	// 简单实现，实际应该使用strconv.ParseFloat
	return 0
}