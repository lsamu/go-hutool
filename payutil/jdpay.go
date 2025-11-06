package payutil

import (
	"bytes"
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
	"sort"
	"strconv"
	"strings"
	"time"
)

// JDPayClient 京东支付客户端
type JDPayClient struct {
	*BaseClient
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
}

// JDPayConfig 京东支付配置
type JDPayConfig struct {
	MerchantID  string `json:"merchant_id"`  // 商户号
	PrivateKey  string `json:"private_key"`  // 商户私钥
	JDPublicKey string `json:"jd_public_key"` // 京东公钥
	Sandbox     bool   `json:"sandbox"`      // 是否沙箱环境
}

// JDPayRequest 京东支付请求
type JDPayRequest struct {
	Version     string `json:"version"`      // 版本号
	Merchant    string `json:"merchant"`     // 商户号
	TradeNum    string `json:"tradeNum"`     // 商户交易号
	TradeName   string `json:"tradeName"`    // 交易名称
	TradeDesc   string `json:"tradeDesc"`    // 交易描述
	TradeTime   string `json:"tradeTime"`    // 交易时间
	Amount      string `json:"amount"`       // 交易金额
	Currency    string `json:"currency"`     // 货币类型
	Note        string `json:"note"`         // 备注
	CallbackUrl string `json:"callbackUrl"`  // 回调地址
	NotifyUrl   string `json:"notifyUrl"`    // 通知地址
	IP          string `json:"ip"`           // 用户IP
	ExpiryTime  string `json:"expiryTime"`   // 过期时间
	OrderType   string `json:"orderType"`    // 订单类型
	IndustryCategoryCode string `json:"industryCategoryCode"` // 行业类别码
	Sign        string `json:"sign"`         // 签名
}

// JDPayResponse 京东支付响应
type JDPayResponse struct {
	Code      string `json:"code"`      // 响应码
	Msg       string `json:"msg"`       // 响应消息
	TradeNum  string `json:"tradeNum"`  // 商户交易号
	JdTradeNum string `json:"jdTradeNum"` // 京东交易号
	Amount    string `json:"amount"`    // 交易金额
	Status    string `json:"status"`    // 交易状态
	PayUrl    string `json:"payUrl"`    // 支付链接
	QrCode    string `json:"qrCode"`    // 二维码
	Sign      string `json:"sign"`      // 签名
}

// NewJDPayClient 创建京东支付客户端
func NewJDPayClient(config *JDPayConfig) (*JDPayClient, error) {
	baseConfig := &PaymentConfig{
		Provider:   JDPay,
		MerchantID: config.MerchantID,
		PrivateKey: config.PrivateKey,
		PublicKey:  config.JDPublicKey,
		Sandbox:    config.Sandbox,
	}
	
	client := &JDPayClient{
		BaseClient: NewBaseClient(baseConfig),
	}
	
	// 解析私钥
	if err := client.parsePrivateKey(config.PrivateKey); err != nil {
		return nil, fmt.Errorf("解析私钥失败: %v", err)
	}
	
	// 解析公钥
	if err := client.parsePublicKey(config.JDPublicKey); err != nil {
		return nil, fmt.Errorf("解析公钥失败: %v", err)
	}
	
	return client, nil
}

// parsePrivateKey 解析私钥
func (c *JDPayClient) parsePrivateKey(privateKeyStr string) error {
	block, _ := pem.Decode([]byte(privateKeyStr))
	if block == nil {
		return fmt.Errorf("私钥格式错误")
	}
	
	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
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
func (c *JDPayClient) parsePublicKey(publicKeyStr string) error {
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
func (c *JDPayClient) CreatePayment(req *PaymentRequest) (*PaymentResponse, error) {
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
func (c *JDPayClient) createQRCodePayment(req *PaymentRequest) (*PaymentResponse, error) {
	jdReq := &JDPayRequest{
		Version:     "V2.0",
		Merchant:    c.Config.MerchantID,
		TradeNum:    req.OrderID,
		TradeName:   req.Subject,
		TradeDesc:   req.Description,
		TradeTime:   time.Now().Format("20060102150405"),
		Amount:      fmt.Sprintf("%.2f", ParseAmount(req.Amount)),
		Currency:    "CNY",
		NotifyUrl:   req.NotifyURL,
		IP:          "127.0.0.1",
		OrderType:   "0", // 实物商品
		IndustryCategoryCode: "A001", // 通用类目
	}
	
	if req.ExpireTime != nil {
		jdReq.ExpiryTime = req.ExpireTime.Format("20060102150405")
	}
	
	// 签名
	sign, err := c.sign(jdReq)
	if err != nil {
		return nil, err
	}
	jdReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/api/payment/v2.0/uniorder", jdReq)
	if err != nil {
		return nil, err
	}
	
	if response.Code != "0000" {
		return nil, fmt.Errorf("京东支付错误: %s", response.Msg)
	}
	
	return &PaymentResponse{
		Success:   true,
		PaymentID: response.JdTradeNum,
		OrderID:   req.OrderID,
		QRCodeURL: response.QrCode,
	}, nil
}

// createH5Payment 创建H5支付
func (c *JDPayClient) createH5Payment(req *PaymentRequest) (*PaymentResponse, error) {
	jdReq := &JDPayRequest{
		Version:     "V2.0",
		Merchant:    c.Config.MerchantID,
		TradeNum:    req.OrderID,
		TradeName:   req.Subject,
		TradeDesc:   req.Description,
		TradeTime:   time.Now().Format("20060102150405"),
		Amount:      fmt.Sprintf("%.2f", ParseAmount(req.Amount)),
		Currency:    "CNY",
		CallbackUrl: req.ReturnURL,
		NotifyUrl:   req.NotifyURL,
		IP:          "127.0.0.1",
		OrderType:   "0",
		IndustryCategoryCode: "A001",
	}
	
	// 签名
	sign, err := c.sign(jdReq)
	if err != nil {
		return nil, err
	}
	jdReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/api/payment/v2.0/h5pay", jdReq)
	if err != nil {
		return nil, err
	}
	
	if response.Code != "0000" {
		return nil, fmt.Errorf("京东支付错误: %s", response.Msg)
	}
	
	return &PaymentResponse{
		Success:    true,
		PaymentID:  response.JdTradeNum,
		OrderID:    req.OrderID,
		PaymentURL: response.PayUrl,
	}, nil
}

// createWebPayment 创建网页支付
func (c *JDPayClient) createWebPayment(req *PaymentRequest) (*PaymentResponse, error) {
	return c.createH5Payment(req) // 网页支付与H5支付类似
}

// QueryPayment 查询支付状态
func (c *JDPayClient) QueryPayment(orderID string) (*PaymentNotification, error) {
	jdReq := &JDPayRequest{
		Version:  "V2.0",
		Merchant: c.Config.MerchantID,
		TradeNum: orderID,
	}
	
	// 签名
	sign, err := c.sign(jdReq)
	if err != nil {
		return nil, err
	}
	jdReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/api/payment/v2.0/query", jdReq)
	if err != nil {
		return nil, err
	}
	
	if response.Code != "0000" {
		return nil, fmt.Errorf("查询失败: %s", response.Msg)
	}
	
	status := c.parseTradeStatus(response.Status)
	
	notification := &PaymentNotification{
		Provider:  JDPay,
		OrderID:   orderID,
		PaymentID: response.JdTradeNum,
		Status:    status,
		TradeNo:   response.JdTradeNum,
	}
	
	if response.Amount != "" {
		if amount, err := strconv.ParseFloat(response.Amount, 64); err == nil {
			notification.Amount = FormatAmount(amount)
		}
	}
	
	return notification, nil
}

// RefundPayment 退款
func (c *JDPayClient) RefundPayment(orderID string, amount int64, reason string) (*PaymentResponse, error) {
	jdReq := &JDPayRequest{
		Version:   "V2.0",
		Merchant:  c.Config.MerchantID,
		TradeNum:  fmt.Sprintf("%s_refund_%d", orderID, time.Now().Unix()),
		Amount:    fmt.Sprintf("%.2f", ParseAmount(amount)),
		Currency:  "CNY",
		TradeTime: time.Now().Format("20060102150405"),
		Note:      reason,
	}
	
	// 签名
	sign, err := c.sign(jdReq)
	if err != nil {
		return nil, err
	}
	jdReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/api/payment/v2.0/refund", jdReq)
	if err != nil {
		return nil, err
	}
	
	if response.Code != "0000" {
		return nil, fmt.Errorf("退款失败: %s", response.Msg)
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
func (c *JDPayClient) VerifyNotification(data map[string]string) (*PaymentNotification, error) {
	// 验证签名
	if !c.verifySign(data) {
		return nil, fmt.Errorf("签名验证失败")
	}
	
	status := c.parseTradeStatus(data["status"])
	
	notification := &PaymentNotification{
		Provider:  JDPay,
		OrderID:   data["tradeNum"],
		PaymentID: data["jdTradeNum"],
		TradeNo:   data["jdTradeNum"],
		Status:    status,
		RawData:   data,
	}
	
	if amount := data["amount"]; amount != "" {
		if amt, err := strconv.ParseFloat(amount, 64); err == nil {
			notification.Amount = FormatAmount(amt)
		}
	}
	
	return notification, nil
}

// request 发送API请求
func (c *JDPayClient) request(path string, req *JDPayRequest) (*JDPayResponse, error) {
	url := c.getAPIURL(path)
	
	// 序列化请求
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	
	// 发送HTTP请求
	httpReq, err := http.NewRequest("POST", url, bytes.NewReader(jsonData))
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
	var response JDPayResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	
	return &response, nil
}

// sign 签名
func (c *JDPayClient) sign(req *JDPayRequest) (string, error) {
	// 构建签名字符串
	signStr := c.buildSignString(req)
	
	// SHA256哈希
	hash := sha256.Sum256([]byte(signStr))
	
	// RSA签名
	signature, err := rsa.SignPKCS1v15(rand.Reader, c.privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return "", err
	}
	
	return base64.StdEncoding.EncodeToString(signature), nil
}

// verifySign 验证签名
func (c *JDPayClient) verifySign(data map[string]string) bool {
	sign := data["sign"]
	if sign == "" {
		return false
	}
	
	// 构建签名字符串
	signStr := c.buildSignStringFromMap(data)
	
	// 解码签名
	signature, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return false
	}
	
	// SHA256哈希
	hash := sha256.Sum256([]byte(signStr))
	
	// 验证签名
	err = rsa.VerifyPKCS1v15(c.publicKey, crypto.SHA256, hash[:], signature)
	return err == nil
}

// buildSignString 构建签名字符串
func (c *JDPayClient) buildSignString(req *JDPayRequest) string {
	params := make(map[string]string)
	
	if req.Version != "" {
		params["version"] = req.Version
	}
	if req.Merchant != "" {
		params["merchant"] = req.Merchant
	}
	if req.TradeNum != "" {
		params["tradeNum"] = req.TradeNum
	}
	if req.TradeName != "" {
		params["tradeName"] = req.TradeName
	}
	if req.TradeDesc != "" {
		params["tradeDesc"] = req.TradeDesc
	}
	if req.TradeTime != "" {
		params["tradeTime"] = req.TradeTime
	}
	if req.Amount != "" {
		params["amount"] = req.Amount
	}
	if req.Currency != "" {
		params["currency"] = req.Currency
	}
	if req.Note != "" {
		params["note"] = req.Note
	}
	if req.CallbackUrl != "" {
		params["callbackUrl"] = req.CallbackUrl
	}
	if req.NotifyUrl != "" {
		params["notifyUrl"] = req.NotifyUrl
	}
	if req.IP != "" {
		params["ip"] = req.IP
	}
	if req.ExpiryTime != "" {
		params["expiryTime"] = req.ExpiryTime
	}
	if req.OrderType != "" {
		params["orderType"] = req.OrderType
	}
	if req.IndustryCategoryCode != "" {
		params["industryCategoryCode"] = req.IndustryCategoryCode
	}
	
	return c.buildSignStringFromMap(params)
}

// buildSignStringFromMap 从map构建签名字符串
func (c *JDPayClient) buildSignStringFromMap(params map[string]string) string {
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
	
	return strings.Join(parts, "&")
}

// parseTradeStatus 解析交易状态
func (c *JDPayClient) parseTradeStatus(status string) PaymentStatus {
	switch status {
	case "2": // 支付成功
		return StatusPaid
	case "4": // 已退款
		return StatusRefunded
	case "1": // 待支付
		return StatusPending
	case "3": // 支付失败
		return StatusFailed
	case "5": // 已取消
		return StatusCancelled
	default:
		return StatusPending
	}
}

// getAPIURL 获取API地址
func (c *JDPayClient) getAPIURL(path string) string {
	if c.Config.Sandbox {
		return "https://paygate-test.jd.com" + path
	}
	return "https://paygate.jd.com" + path
}