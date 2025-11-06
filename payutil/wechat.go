package payutil

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// WechatClient 微信支付客户端
type WechatClient struct {
	*BaseClient
}

// WechatConfig 微信支付配置
type WechatConfig struct {
	AppID     string `json:"app_id"`     // 应用ID
	MchID     string `json:"mch_id"`     // 商户ID
	APIKey    string `json:"api_key"`    // API密钥
	AppSecret string `json:"app_secret"` // 应用密钥
	Sandbox   bool   `json:"sandbox"`    // 是否沙箱环境
}

// WechatRequest 微信支付请求
type WechatRequest struct {
	XMLName        xml.Name `xml:"xml"`
	AppID          string   `xml:"appid"`
	MchID          string   `xml:"mch_id"`
	NonceStr       string   `xml:"nonce_str"`
	Sign           string   `xml:"sign"`
	SignType       string   `xml:"sign_type,omitempty"`
	Body           string   `xml:"body"`
	OutTradeNo     string   `xml:"out_trade_no"`
	TotalFee       int      `xml:"total_fee"`
	SpbillCreateIP string   `xml:"spbill_create_ip"`
	NotifyURL      string   `xml:"notify_url"`
	TradeType      string   `xml:"trade_type"`
	ProductID      string   `xml:"product_id,omitempty"`
	OpenID         string   `xml:"openid,omitempty"`
	SceneInfo      string   `xml:"scene_info,omitempty"`
}

// WechatResponse 微信支付响应
type WechatResponse struct {
	XMLName    xml.Name `xml:"xml"`
	ReturnCode string   `xml:"return_code"`
	ReturnMsg  string   `xml:"return_msg"`
	AppID      string   `xml:"appid"`
	MchID      string   `xml:"mch_id"`
	NonceStr   string   `xml:"nonce_str"`
	Sign       string   `xml:"sign"`
	ResultCode string   `xml:"result_code"`
	ErrCode    string   `xml:"err_code"`
	ErrCodeDes string   `xml:"err_code_des"`
	
	// 统一下单返回
	PrepayID  string `xml:"prepay_id"`
	TradeType string `xml:"trade_type"`
	CodeURL   string `xml:"code_url"`
	
	// 查询订单返回
	TradeState     string `xml:"trade_state"`
	TradeStateDesc string `xml:"trade_state_desc"`
	TransactionID  string `xml:"transaction_id"`
	OutTradeNo     string `xml:"out_trade_no"`
	TotalFee       int    `xml:"total_fee"`
	TimeEnd        string `xml:"time_end"`
	OpenID         string `xml:"openid"`
}

// NewWechatClient 创建微信支付客户端
func NewWechatClient(config *WechatConfig) *WechatClient {
	baseConfig := &PaymentConfig{
		Provider:   WeChat,
		AppID:      config.AppID,
		MerchantID: config.MchID,
		APIKey:     config.APIKey,
		AppSecret:  config.AppSecret,
		Sandbox:    config.Sandbox,
	}
	
	return &WechatClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// CreatePayment 创建支付
func (c *WechatClient) CreatePayment(req *PaymentRequest) (*PaymentResponse, error) {
	switch req.Method {
	case QRCode:
		return c.createQRCodePayment(req)
	case H5:
		return c.createH5Payment(req)
	case APP:
		return c.createAppPayment(req)
	case MiniProgram:
		return c.createMiniProgramPayment(req)
	default:
		return nil, fmt.Errorf("不支持的支付方式: %s", req.Method)
	}
}

// createQRCodePayment 创建扫码支付
func (c *WechatClient) createQRCodePayment(req *PaymentRequest) (*PaymentResponse, error) {
	wechatReq := &WechatRequest{
		AppID:          c.Config.AppID,
		MchID:          c.Config.MerchantID,
		NonceStr:       c.generateNonceStr(),
		Body:           req.Subject,
		OutTradeNo:     req.OrderID,
		TotalFee:       int(req.Amount),
		SpbillCreateIP: "127.0.0.1",
		NotifyURL:      req.NotifyURL,
		TradeType:      "NATIVE",
		ProductID:      req.OrderID,
	}
	
	// 签名
	wechatReq.Sign = c.sign(wechatReq)
	
	// 发送请求
	response, err := c.unifiedOrder(wechatReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "SUCCESS" || response.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("微信支付错误: %s", response.ReturnMsg)
	}
	
	return &PaymentResponse{
		Success:   true,
		PaymentID: response.PrepayID,
		OrderID:   req.OrderID,
		QRCodeURL: response.CodeURL,
	}, nil
}

// createH5Payment 创建H5支付
func (c *WechatClient) createH5Payment(req *PaymentRequest) (*PaymentResponse, error) {
	sceneInfo := `{"h5_info": {"type":"Wap","wap_url":"` + req.ReturnURL + `","wap_name":"H5支付"}}`
	
	wechatReq := &WechatRequest{
		AppID:          c.Config.AppID,
		MchID:          c.Config.MerchantID,
		NonceStr:       c.generateNonceStr(),
		Body:           req.Subject,
		OutTradeNo:     req.OrderID,
		TotalFee:       int(req.Amount),
		SpbillCreateIP: "127.0.0.1",
		NotifyURL:      req.NotifyURL,
		TradeType:      "MWEB",
		SceneInfo:      sceneInfo,
	}
	
	// 签名
	wechatReq.Sign = c.sign(wechatReq)
	
	// 发送请求
	response, err := c.unifiedOrder(wechatReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "SUCCESS" || response.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("微信支付错误: %s", response.ReturnMsg)
	}
	
	return &PaymentResponse{
		Success:    true,
		PaymentID:  response.PrepayID,
		OrderID:    req.OrderID,
		PaymentURL: response.CodeURL, // H5支付返回的是mweb_url
	}, nil
}

// createAppPayment 创建APP支付
func (c *WechatClient) createAppPayment(req *PaymentRequest) (*PaymentResponse, error) {
	wechatReq := &WechatRequest{
		AppID:          c.Config.AppID,
		MchID:          c.Config.MerchantID,
		NonceStr:       c.generateNonceStr(),
		Body:           req.Subject,
		OutTradeNo:     req.OrderID,
		TotalFee:       int(req.Amount),
		SpbillCreateIP: "127.0.0.1",
		NotifyURL:      req.NotifyURL,
		TradeType:      "APP",
	}
	
	// 签名
	wechatReq.Sign = c.sign(wechatReq)
	
	// 发送请求
	response, err := c.unifiedOrder(wechatReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "SUCCESS" || response.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("微信支付错误: %s", response.ReturnMsg)
	}
	
	// 构建APP支付参数
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonceStr := c.generateNonceStr()
	
	appParams := map[string]string{
		"appid":     c.Config.AppID,
		"partnerid": c.Config.MerchantID,
		"prepayid":  response.PrepayID,
		"package":   "Sign=WXPay",
		"noncestr":  nonceStr,
		"timestamp": timestamp,
	}
	
	// 签名APP参数
	appSign := c.signMap(appParams)
	appParams["sign"] = appSign
	
	return &PaymentResponse{
		Success:   true,
		PaymentID: response.PrepayID,
		OrderID:   req.OrderID,
		Extra:     appParams,
	}, nil
}

// createMiniProgramPayment 创建小程序支付
func (c *WechatClient) createMiniProgramPayment(req *PaymentRequest) (*PaymentResponse, error) {
	openID := req.Extra["openid"]
	if openID == "" {
		return nil, fmt.Errorf("小程序支付需要openid")
	}
	
	wechatReq := &WechatRequest{
		AppID:          c.Config.AppID,
		MchID:          c.Config.MerchantID,
		NonceStr:       c.generateNonceStr(),
		Body:           req.Subject,
		OutTradeNo:     req.OrderID,
		TotalFee:       int(req.Amount),
		SpbillCreateIP: "127.0.0.1",
		NotifyURL:      req.NotifyURL,
		TradeType:      "JSAPI",
		OpenID:         openID,
	}
	
	// 签名
	wechatReq.Sign = c.sign(wechatReq)
	
	// 发送请求
	response, err := c.unifiedOrder(wechatReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "SUCCESS" || response.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("微信支付错误: %s", response.ReturnMsg)
	}
	
	// 构建小程序支付参数
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	nonceStr := c.generateNonceStr()
	
	jsapiParams := map[string]string{
		"appId":     c.Config.AppID,
		"timeStamp": timestamp,
		"nonceStr":  nonceStr,
		"package":   "prepay_id=" + response.PrepayID,
		"signType":  "MD5",
	}
	
	// 签名小程序参数
	jsapiSign := c.signMap(jsapiParams)
	jsapiParams["paySign"] = jsapiSign
	
	return &PaymentResponse{
		Success:   true,
		PaymentID: response.PrepayID,
		OrderID:   req.OrderID,
		Extra:     jsapiParams,
	}, nil
}

// QueryPayment 查询支付状态
func (c *WechatClient) QueryPayment(orderID string) (*PaymentNotification, error) {
	wechatReq := &WechatRequest{
		AppID:      c.Config.AppID,
		MchID:      c.Config.MerchantID,
		NonceStr:   c.generateNonceStr(),
		OutTradeNo: orderID,
	}
	
	// 签名
	wechatReq.Sign = c.sign(wechatReq)
	
	// 发送请求
	response, err := c.orderQuery(wechatReq)
	if err != nil {
		return nil, err
	}
	
	if response.ReturnCode != "SUCCESS" || response.ResultCode != "SUCCESS" {
		return nil, fmt.Errorf("查询失败: %s", response.ReturnMsg)
	}
	
	status := c.parseTradeState(response.TradeState)
	
	notification := &PaymentNotification{
		Provider:  WeChat,
		OrderID:   orderID,
		PaymentID: response.TransactionID,
		Status:    status,
		TradeNo:   response.TransactionID,
		Amount:    int64(response.TotalFee),
		BuyerID:   response.OpenID,
	}
	
	if response.TimeEnd != "" {
		if paidTime, err := time.Parse("20060102150405", response.TimeEnd); err == nil {
			notification.PaidTime = &paidTime
		}
	}
	
	return notification, nil
}

// RefundPayment 退款
func (c *WechatClient) RefundPayment(orderID string, amount int64, reason string) (*PaymentResponse, error) {
	// 微信退款需要证书，这里简化实现
	return &PaymentResponse{
		Success: false,
		Error:   "微信退款需要配置证书",
	}, nil
}

// VerifyNotification 验证支付通知
func (c *WechatClient) VerifyNotification(data map[string]string) (*PaymentNotification, error) {
	// 验证签名
	if !c.verifySign(data) {
		return nil, fmt.Errorf("签名验证失败")
	}
	
	if data["return_code"] != "SUCCESS" || data["result_code"] != "SUCCESS" {
		return nil, fmt.Errorf("支付失败: %s", data["return_msg"])
	}
	
	status := StatusPaid // 通知成功即为支付成功
	
	notification := &PaymentNotification{
		Provider:  WeChat,
		OrderID:   data["out_trade_no"],
		PaymentID: data["transaction_id"],
		TradeNo:   data["transaction_id"],
		Status:    status,
		BuyerID:   data["openid"],
		RawData:   data,
	}
	
	if totalFee := data["total_fee"]; totalFee != "" {
		if fee, err := strconv.ParseInt(totalFee, 10, 64); err == nil {
			notification.Amount = fee
		}
	}
	
	if timeEnd := data["time_end"]; timeEnd != "" {
		if paidTime, err := time.Parse("20060102150405", timeEnd); err == nil {
			notification.PaidTime = &paidTime
		}
	}
	
	return notification, nil
}

// unifiedOrder 统一下单
func (c *WechatClient) unifiedOrder(req *WechatRequest) (*WechatResponse, error) {
	url := c.getAPIURL("/pay/unifiedorder")
	return c.request(url, req)
}

// orderQuery 查询订单
func (c *WechatClient) orderQuery(req *WechatRequest) (*WechatResponse, error) {
	url := c.getAPIURL("/pay/orderquery")
	return c.request(url, req)
}

// request 发送请求
func (c *WechatClient) request(url string, req *WechatRequest) (*WechatResponse, error) {
	// 序列化XML
	xmlData, err := xml.Marshal(req)
	if err != nil {
		return nil, err
	}
	
	// 发送HTTP请求
	resp, err := http.Post(url, "application/xml", bytes.NewReader(xmlData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	// 解析XML响应
	var response WechatResponse
	if err := xml.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	
	return &response, nil
}

// sign 签名
func (c *WechatClient) sign(req *WechatRequest) string {
	params := c.structToMap(req)
	return c.signMap(params)
}

// signMap 签名map
func (c *WechatClient) signMap(params map[string]string) string {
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
	
	// MD5签名
	hash := md5.Sum([]byte(signStr))
	return strings.ToUpper(hex.EncodeToString(hash[:]))
}

// verifySign 验证签名
func (c *WechatClient) verifySign(params map[string]string) bool {
	sign := params["sign"]
	if sign == "" {
		return false
	}
	
	expectedSign := c.signMap(params)
	return strings.ToUpper(sign) == expectedSign
}

// generateNonceStr 生成随机字符串
func (c *WechatClient) generateNonceStr() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, 32)
	for i := range result {
		result[i] = chars[rand.Intn(len(chars))]
	}
	return string(result)
}

// structToMap 结构体转map
func (c *WechatClient) structToMap(req *WechatRequest) map[string]string {
	params := make(map[string]string)
	
	if req.AppID != "" {
		params["appid"] = req.AppID
	}
	if req.MchID != "" {
		params["mch_id"] = req.MchID
	}
	if req.NonceStr != "" {
		params["nonce_str"] = req.NonceStr
	}
	if req.Body != "" {
		params["body"] = req.Body
	}
	if req.OutTradeNo != "" {
		params["out_trade_no"] = req.OutTradeNo
	}
	if req.TotalFee > 0 {
		params["total_fee"] = strconv.Itoa(req.TotalFee)
	}
	if req.SpbillCreateIP != "" {
		params["spbill_create_ip"] = req.SpbillCreateIP
	}
	if req.NotifyURL != "" {
		params["notify_url"] = req.NotifyURL
	}
	if req.TradeType != "" {
		params["trade_type"] = req.TradeType
	}
	if req.ProductID != "" {
		params["product_id"] = req.ProductID
	}
	if req.OpenID != "" {
		params["openid"] = req.OpenID
	}
	if req.SceneInfo != "" {
		params["scene_info"] = req.SceneInfo
	}
	
	return params
}

// parseTradeState 解析交易状态
func (c *WechatClient) parseTradeState(tradeState string) PaymentStatus {
	switch tradeState {
	case "SUCCESS":
		return StatusPaid
	case "REFUND":
		return StatusRefunded
	case "NOTPAY":
		return StatusPending
	case "CLOSED":
		return StatusCancelled
	case "REVOKED":
		return StatusCancelled
	case "USERPAYING":
		return StatusPending
	case "PAYERROR":
		return StatusFailed
	default:
		return StatusFailed
	}
}

// getAPIURL 获取API地址
func (c *WechatClient) getAPIURL(path string) string {
	if c.Config.Sandbox {
		return "https://api.mch.weixin.qq.com/sandboxnew" + path
	}
	return "https://api.mch.weixin.qq.com" + path
}