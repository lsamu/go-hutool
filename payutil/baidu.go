package payutil

import (
	"crypto/md5"
	"encoding/hex"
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

// BaiduPayClient 百度支付客户端
type BaiduPayClient struct {
	*BaseClient
}

// BaiduPayConfig 百度支付配置
type BaiduPayConfig struct {
	AppID      string `json:"app_id"`      // 应用ID
	AppSecret  string `json:"app_secret"`  // 应用密钥
	MerchantID string `json:"merchant_id"` // 商户ID
	APIKey     string `json:"api_key"`     // API密钥
	Sandbox    bool   `json:"sandbox"`     // 是否沙箱环境
}

// BaiduPayRequest 百度支付请求
type BaiduPayRequest struct {
	ServiceCode   string `json:"service_code"`   // 服务代码
	SpNo          string `json:"sp_no"`          // 商户号
	OrderNo       string `json:"order_no"`       // 订单号
	BaiduOrderNo  string `json:"baidu_order_no"` // 百度订单号
	GoodsName     string `json:"goods_name"`     // 商品名称
	GoodsDesc     string `json:"goods_desc"`     // 商品描述
	TotalAmount   string `json:"total_amount"`   // 总金额
	Currency      string `json:"currency"`       // 货币
	ReturnUrl     string `json:"return_url"`     // 返回URL
	NotifyUrl     string `json:"notify_url"`     // 通知URL
	ExpireTime    string `json:"expire_time"`    // 过期时间
	PayType       string `json:"pay_type"`       // 支付类型
	BankNo        string `json:"bank_no"`        // 银行编号
	PageUrl       string `json:"page_url"`       // 页面URL
	Timestamp     string `json:"timestamp"`      // 时间戳
	Nonce         string `json:"nonce"`          // 随机数
	Sign          string `json:"sign"`           // 签名
	SignMethod    string `json:"sign_method"`    // 签名方法
}

// BaiduPayResponse 百度支付响应
type BaiduPayResponse struct {
	ErrNo         int    `json:"errno"`          // 错误码
	Msg           string `json:"msg"`            // 消息
	Data          BaiduPayData `json:"data"`     // 数据
}

// BaiduPayData 百度支付数据
type BaiduPayData struct {
	OrderNo       string `json:"orderNo"`       // 订单号
	BaiduOrderNo  string `json:"baiduOrderNo"`  // 百度订单号
	TotalAmount   string `json:"totalAmount"`   // 总金额
	PayUrl        string `json:"payUrl"`        // 支付URL
	QrCode        string `json:"qrCode"`        // 二维码
	Status        string `json:"status"`        // 状态
	PayTime       string `json:"payTime"`       // 支付时间
	FinishTime    string `json:"finishTime"`    // 完成时间
}

// NewBaiduPayClient 创建百度支付客户端
func NewBaiduPayClient(config *BaiduPayConfig) *BaiduPayClient {
	baseConfig := &PaymentConfig{
		Provider:   BaiduPay,
		AppID:      config.AppID,
		AppSecret:  config.AppSecret,
		MerchantID: config.MerchantID,
		APIKey:     config.APIKey,
		Sandbox:    config.Sandbox,
	}
	
	return &BaiduPayClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// CreatePayment 创建支付
func (c *BaiduPayClient) CreatePayment(req *PaymentRequest) (*PaymentResponse, error) {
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
func (c *BaiduPayClient) createQRCodePayment(req *PaymentRequest) (*PaymentResponse, error) {
	baiduReq := &BaiduPayRequest{
		ServiceCode: "1", // 即时到账
		SpNo:        c.Config.MerchantID,
		OrderNo:     req.OrderID,
		GoodsName:   req.Subject,
		GoodsDesc:   req.Description,
		TotalAmount: fmt.Sprintf("%.2f", ParseAmount(req.Amount)),
		Currency:    string(req.Currency),
		NotifyUrl:   req.NotifyURL,
		PayType:     "2", // 扫码支付
		Timestamp:   strconv.FormatInt(time.Now().Unix(), 10),
		Nonce:       c.generateNonce(),
		SignMethod:  "MD5",
	}
	
	if req.ExpireTime != nil {
		baiduReq.ExpireTime = strconv.FormatInt(req.ExpireTime.Unix(), 10)
	}
	
	// 签名
	sign := c.sign(baiduReq)
	baiduReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/rest/2.0/smartapp/pay/paymentservice/tp", baiduReq)
	if err != nil {
		return nil, err
	}
	
	if response.ErrNo != 0 {
		return nil, fmt.Errorf("百度支付错误: %s", response.Msg)
	}
	
	return &PaymentResponse{
		Success:   true,
		PaymentID: response.Data.BaiduOrderNo,
		OrderID:   req.OrderID,
		QRCodeURL: response.Data.QrCode,
	}, nil
}

// createH5Payment 创建H5支付
func (c *BaiduPayClient) createH5Payment(req *PaymentRequest) (*PaymentResponse, error) {
	baiduReq := &BaiduPayRequest{
		ServiceCode: "1",
		SpNo:        c.Config.MerchantID,
		OrderNo:     req.OrderID,
		GoodsName:   req.Subject,
		GoodsDesc:   req.Description,
		TotalAmount: fmt.Sprintf("%.2f", ParseAmount(req.Amount)),
		Currency:    string(req.Currency),
		ReturnUrl:   req.ReturnURL,
		NotifyUrl:   req.NotifyURL,
		PayType:     "3", // H5支付
		Timestamp:   strconv.FormatInt(time.Now().Unix(), 10),
		Nonce:       c.generateNonce(),
		SignMethod:  "MD5",
	}
	
	// 签名
	sign := c.sign(baiduReq)
	baiduReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/rest/2.0/smartapp/pay/paymentservice/tp", baiduReq)
	if err != nil {
		return nil, err
	}
	
	if response.ErrNo != 0 {
		return nil, fmt.Errorf("百度支付错误: %s", response.Msg)
	}
	
	return &PaymentResponse{
		Success:    true,
		PaymentID:  response.Data.BaiduOrderNo,
		OrderID:    req.OrderID,
		PaymentURL: response.Data.PayUrl,
	}, nil
}

// createWebPayment 创建网页支付
func (c *BaiduPayClient) createWebPayment(req *PaymentRequest) (*PaymentResponse, error) {
	baiduReq := &BaiduPayRequest{
		ServiceCode: "1",
		SpNo:        c.Config.MerchantID,
		OrderNo:     req.OrderID,
		GoodsName:   req.Subject,
		GoodsDesc:   req.Description,
		TotalAmount: fmt.Sprintf("%.2f", ParseAmount(req.Amount)),
		Currency:    string(req.Currency),
		ReturnUrl:   req.ReturnURL,
		NotifyUrl:   req.NotifyURL,
		PayType:     "1", // 网页支付
		Timestamp:   strconv.FormatInt(time.Now().Unix(), 10),
		Nonce:       c.generateNonce(),
		SignMethod:  "MD5",
	}
	
	// 签名
	sign := c.sign(baiduReq)
	baiduReq.Sign = sign
	
	// 构建表单数据
	formData := c.buildFormData(baiduReq)
	
	return &PaymentResponse{
		Success:  true,
		OrderID:  req.OrderID,
		FormData: formData,
	}, nil
}

// QueryPayment 查询支付状态
func (c *BaiduPayClient) QueryPayment(orderID string) (*PaymentNotification, error) {
	baiduReq := &BaiduPayRequest{
		ServiceCode: "2", // 查询订单
		SpNo:        c.Config.MerchantID,
		OrderNo:     orderID,
		Timestamp:   strconv.FormatInt(time.Now().Unix(), 10),
		Nonce:       c.generateNonce(),
		SignMethod:  "MD5",
	}
	
	// 签名
	sign := c.sign(baiduReq)
	baiduReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/rest/2.0/smartapp/pay/paymentservice/tp", baiduReq)
	if err != nil {
		return nil, err
	}
	
	if response.ErrNo != 0 {
		return nil, fmt.Errorf("查询失败: %s", response.Msg)
	}
	
	status := c.parsePaymentStatus(response.Data.Status)
	
	notification := &PaymentNotification{
		Provider:  BaiduPay,
		OrderID:   orderID,
		PaymentID: response.Data.BaiduOrderNo,
		Status:    status,
		TradeNo:   response.Data.BaiduOrderNo,
	}
	
	if response.Data.TotalAmount != "" {
		if amount, err := strconv.ParseFloat(response.Data.TotalAmount, 64); err == nil {
			notification.Amount = FormatAmount(amount)
		}
	}
	
	if response.Data.PayTime != "" {
		if payTime, err := time.Parse("20060102150405", response.Data.PayTime); err == nil {
			notification.PaidTime = &payTime
		}
	}
	
	return notification, nil
}

// RefundPayment 退款
func (c *BaiduPayClient) RefundPayment(orderID string, amount int64, reason string) (*PaymentResponse, error) {
	baiduReq := &BaiduPayRequest{
		ServiceCode: "3", // 退款
		SpNo:        c.Config.MerchantID,
		OrderNo:     fmt.Sprintf("%s_refund_%d", orderID, time.Now().Unix()),
		TotalAmount: fmt.Sprintf("%.2f", ParseAmount(amount)),
		Currency:    "CNY",
		GoodsDesc:   reason,
		Timestamp:   strconv.FormatInt(time.Now().Unix(), 10),
		Nonce:       c.generateNonce(),
		SignMethod:  "MD5",
	}
	
	// 签名
	sign := c.sign(baiduReq)
	baiduReq.Sign = sign
	
	// 发送请求
	response, err := c.request("/rest/2.0/smartapp/pay/paymentservice/tp", baiduReq)
	if err != nil {
		return nil, err
	}
	
	if response.ErrNo != 0 {
		return nil, fmt.Errorf("退款失败: %s", response.Msg)
	}
	
	return &PaymentResponse{
		Success: true,
		OrderID: orderID,
		Extra: map[string]string{
			"refund_amount": response.Data.TotalAmount,
		},
	}, nil
}

// VerifyNotification 验证支付通知
func (c *BaiduPayClient) VerifyNotification(data map[string]string) (*PaymentNotification, error) {
	// 验证签名
	if !c.verifySign(data) {
		return nil, fmt.Errorf("签名验证失败")
	}
	
	if data["errno"] != "0" {
		return nil, fmt.Errorf("支付失败: %s", data["msg"])
	}
	
	status := c.parsePaymentStatus(data["status"])
	
	notification := &PaymentNotification{
		Provider:  BaiduPay,
		OrderID:   data["orderNo"],
		PaymentID: data["baiduOrderNo"],
		TradeNo:   data["baiduOrderNo"],
		Status:    status,
		RawData:   data,
	}
	
	if amount := data["totalAmount"]; amount != "" {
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
func (c *BaiduPayClient) request(path string, req *BaiduPayRequest) (*BaiduPayResponse, error) {
	apiURL := c.getAPIURL(path)
	
	// 构建表单数据
	formData := c.buildFormData(req)
	values := url.Values{}
	for k, v := range formData {
		values.Set(k, v)
	}
	
	// 发送HTTP请求
	resp, err := http.PostForm(apiURL, values)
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
	var response BaiduPayResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	
	return &response, nil
}

// sign 签名
func (c *BaiduPayClient) sign(req *BaiduPayRequest) string {
	// 构建签名字符串
	signStr := c.buildSignString(req)
	
	// MD5签名
	hash := md5.Sum([]byte(signStr))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// verifySign 验证签名
func (c *BaiduPayClient) verifySign(data map[string]string) bool {
	sign := data["sign"]
	if sign == "" {
		return false
	}
	
	// 构建签名字符串
	signStr := c.buildSignStringFromMap(data)
	
	// MD5签名
	hash := md5.Sum([]byte(signStr))
	expectedSign := strings.ToUpper(hex.EncodeToString(hash[:]))
	
	return strings.ToUpper(sign) == expectedSign
}

// buildSignString 构建签名字符串
func (c *BaiduPayClient) buildSignString(req *BaiduPayRequest) string {
	params := make(map[string]string)
	
	if req.ServiceCode != "" {
		params["service_code"] = req.ServiceCode
	}
	if req.SpNo != "" {
		params["sp_no"] = req.SpNo
	}
	if req.OrderNo != "" {
		params["order_no"] = req.OrderNo
	}
	if req.BaiduOrderNo != "" {
		params["baidu_order_no"] = req.BaiduOrderNo
	}
	if req.GoodsName != "" {
		params["goods_name"] = req.GoodsName
	}
	if req.GoodsDesc != "" {
		params["goods_desc"] = req.GoodsDesc
	}
	if req.TotalAmount != "" {
		params["total_amount"] = req.TotalAmount
	}
	if req.Currency != "" {
		params["currency"] = req.Currency
	}
	if req.ReturnUrl != "" {
		params["return_url"] = req.ReturnUrl
	}
	if req.NotifyUrl != "" {
		params["notify_url"] = req.NotifyUrl
	}
	if req.ExpireTime != "" {
		params["expire_time"] = req.ExpireTime
	}
	if req.PayType != "" {
		params["pay_type"] = req.PayType
	}
	if req.BankNo != "" {
		params["bank_no"] = req.BankNo
	}
	if req.PageUrl != "" {
		params["page_url"] = req.PageUrl
	}
	if req.Timestamp != "" {
		params["timestamp"] = req.Timestamp
	}
	if req.Nonce != "" {
		params["nonce"] = req.Nonce
	}
	if req.SignMethod != "" {
		params["sign_method"] = req.SignMethod
	}
	
	return c.buildSignStringFromMap(params)
}

// buildSignStringFromMap 从map构建签名字符串
func (c *BaiduPayClient) buildSignStringFromMap(params map[string]string) string {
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
	
	signStr := strings.Join(parts, "&") + "&key=" + c.Config.APIKey
	return signStr
}

// buildFormData 构建表单数据
func (c *BaiduPayClient) buildFormData(req *BaiduPayRequest) map[string]string {
	formData := make(map[string]string)
	
	if req.ServiceCode != "" {
		formData["service_code"] = req.ServiceCode
	}
	if req.SpNo != "" {
		formData["sp_no"] = req.SpNo
	}
	if req.OrderNo != "" {
		formData["order_no"] = req.OrderNo
	}
	if req.BaiduOrderNo != "" {
		formData["baidu_order_no"] = req.BaiduOrderNo
	}
	if req.GoodsName != "" {
		formData["goods_name"] = req.GoodsName
	}
	if req.GoodsDesc != "" {
		formData["goods_desc"] = req.GoodsDesc
	}
	if req.TotalAmount != "" {
		formData["total_amount"] = req.TotalAmount
	}
	if req.Currency != "" {
		formData["currency"] = req.Currency
	}
	if req.ReturnUrl != "" {
		formData["return_url"] = req.ReturnUrl
	}
	if req.NotifyUrl != "" {
		formData["notify_url"] = req.NotifyUrl
	}
	if req.ExpireTime != "" {
		formData["expire_time"] = req.ExpireTime
	}
	if req.PayType != "" {
		formData["pay_type"] = req.PayType
	}
	if req.BankNo != "" {
		formData["bank_no"] = req.BankNo
	}
	if req.PageUrl != "" {
		formData["page_url"] = req.PageUrl
	}
	if req.Timestamp != "" {
		formData["timestamp"] = req.Timestamp
	}
	if req.Nonce != "" {
		formData["nonce"] = req.Nonce
	}
	if req.SignMethod != "" {
		formData["sign_method"] = req.SignMethod
	}
	if req.Sign != "" {
		formData["sign"] = req.Sign
	}
	
	return formData
}

// generateNonce 生成随机数
func (c *BaiduPayClient) generateNonce() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// parsePaymentStatus 解析支付状态
func (c *BaiduPayClient) parsePaymentStatus(status string) PaymentStatus {
	switch status {
	case "1": // 支付成功
		return StatusPaid
	case "2": // 待支付
		return StatusPending
	case "3": // 支付失败
		return StatusFailed
	case "4": // 已取消
		return StatusCancelled
	case "5": // 已退款
		return StatusRefunded
	default:
		return StatusPending
	}
}

// getAPIURL 获取API地址
func (c *BaiduPayClient) getAPIURL(path string) string {
	if c.Config.Sandbox {
		return "https://spay.baidu.com" + path
	}
	return "https://spay.baidu.com" + path
}