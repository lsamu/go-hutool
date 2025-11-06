package storageutil

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// TencentCOSStorage 腾讯云COS存储
type TencentCOSStorage struct {
	endpoint  string
	bucket    string
	region    string
	secretID  string
	secretKey string
	client    *http.Client
}

// NewTencentCOSStorage 创建腾讯云COS存储
func NewTencentCOSStorage(endpoint, bucket, region, secretID, secretKey string) *TencentCOSStorage {
	return &TencentCOSStorage{
		endpoint:  strings.TrimSuffix(endpoint, "/"),
		bucket:    bucket,
		region:    region,
		secretID:  secretID,
		secretKey: secretKey,
		client:    &http.Client{Timeout: 30 * time.Second},
	}
}

// getObjectURL 获取对象URL
func (cos *TencentCOSStorage) getObjectURL(key string) string {
	return fmt.Sprintf("%s/%s", cos.endpoint, key)
}

// signRequest 签名请求
func (cos *TencentCOSStorage) signRequest(method, key string, headers map[string]string) string {
	// 腾讯云COS签名算法
	now := time.Now()
	
	// 构建签名字符串
	var signParts []string
	
	// HTTP方法
	signParts = append(signParts, strings.ToLower(method))
	
	// URI路径
	signParts = append(signParts, "/"+key)
	
	// 查询参数（暂时为空）
	signParts = append(signParts, "")
	
	// 头部参数
	var headerKeys []string
	var headerValues []string
	for k, v := range headers {
		lowerKey := strings.ToLower(k)
		if lowerKey == "host" || lowerKey == "content-type" || strings.HasPrefix(lowerKey, "x-cos-") {
			headerKeys = append(headerKeys, lowerKey)
			headerValues = append(headerValues, fmt.Sprintf("%s=%s", lowerKey, v))
		}
	}
	sort.Strings(headerKeys)
	sort.Strings(headerValues)
	
	signParts = append(signParts, strings.Join(headerKeys, ";"))
	signParts = append(signParts, strings.Join(headerValues, "&"))
	
	// 生成签名
	stringToSign := strings.Join(signParts, "\n")
	
	// 时间范围
	startTime := now.Unix()
	endTime := startTime + 3600 // 1小时有效期
	keyTime := fmt.Sprintf("%d;%d", startTime, endTime)
	
	// 签名密钥
	h := hmac.New(sha1.New, []byte(cos.secretKey))
	h.Write([]byte(keyTime))
	signKey := hex.EncodeToString(h.Sum(nil))
	
	// 字符串签名
	h = hmac.New(sha1.New, []byte(signKey))
	h.Write([]byte(stringToSign))
	stringSignature := hex.EncodeToString(h.Sum(nil))
	
	// 最终签名
	return fmt.Sprintf("q-sign-algorithm=sha1&q-ak=%s&q-sign-time=%s&q-key-time=%s&q-header-list=%s&q-url-param-list=&q-signature=%s",
		cos.secretID, keyTime, keyTime, strings.Join(headerKeys, ";"), stringSignature)
}

// makeRequest 发送请求
func (cos *TencentCOSStorage) makeRequest(method, key string, body io.Reader, headers map[string]string) (*http.Response, error) {
	url := cos.getObjectURL(key)
	
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	
	// 设置默认头部
	if headers == nil {
		headers = make(map[string]string)
	}
	
	// 设置Host头部
	headers["Host"] = fmt.Sprintf("%s.cos.%s.myqcloud.com", cos.bucket, cos.region)
	
	// 设置头部
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	
	// 签名请求
	auth := cos.signRequest(method, key, headers)
	req.Header.Set("Authorization", auth)
	
	return cos.client.Do(req)
}

// Put 存储对象
func (cos *TencentCOSStorage) Put(key string, data []byte) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	headers := map[string]string{
		"Content-Type":   GetMimeType(key),
		"Content-Length": fmt.Sprintf("%d", len(data)),
	}
	
	resp, err := cos.makeRequest("PUT", key, bytes.NewReader(data), headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("COS error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// PutReader 从Reader存储对象
func (cos *TencentCOSStorage) PutReader(key string, reader io.Reader) error {
	data, err := ioutil.ReadAll(reader)
	if err != nil {
		return err
	}
	
	return cos.Put(key, data)
}

// Get 获取对象
func (cos *TencentCOSStorage) Get(key string) ([]byte, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	resp, err := cos.makeRequest("GET", key, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("COS error: %s - %s", resp.Status, string(body))
	}
	
	return ioutil.ReadAll(resp.Body)
}

// GetReader 获取对象Reader
func (cos *TencentCOSStorage) GetReader(key string) (io.ReadCloser, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	resp, err := cos.makeRequest("GET", key, nil, nil)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("COS error: %s - %s", resp.Status, string(body))
	}
	
	return resp.Body, nil
}

// Delete 删除对象
func (cos *TencentCOSStorage) Delete(key string) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	resp, err := cos.makeRequest("DELETE", key, nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotFound {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("COS error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// Exists 检查对象是否存在
func (cos *TencentCOSStorage) Exists(key string) (bool, error) {
	if err := ValidateKey(key); err != nil {
		return false, err
	}
	
	resp, err := cos.makeRequest("HEAD", key, nil, nil)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusOK {
		return true, nil
	}
	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	
	return false, fmt.Errorf("COS error: %s", resp.Status)
}

// List 列出对象
func (cos *TencentCOSStorage) List(prefix string) ([]string, error) {
	// 构建列表请求URL
	listURL := cos.endpoint
	params := url.Values{}
	if prefix != "" {
		params.Set("prefix", prefix)
	}
	params.Set("max-keys", "1000")
	
	if len(params) > 0 {
		listURL += "?" + params.Encode()
	}
	
	req, err := http.NewRequest("GET", listURL, nil)
	if err != nil {
		return nil, err
	}
	
	// 设置头部和签名
	headers := map[string]string{
		"Host": fmt.Sprintf("%s.cos.%s.myqcloud.com", cos.bucket, cos.region),
	}
	
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	
	auth := cos.signRequest("GET", "", headers)
	req.Header.Set("Authorization", auth)
	
	resp, err := cos.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("COS error: %s - %s", resp.Status, string(body))
	}
	
	// 解析XML响应（简化实现）
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	// 简单的XML解析，提取Key标签内容
	var keys []string
	content := string(body)
	for {
		start := strings.Index(content, "<Key>")
		if start == -1 {
			break
		}
		start += 5
		end := strings.Index(content[start:], "</Key>")
		if end == -1 {
			break
		}
		key := content[start : start+end]
		keys = append(keys, key)
		content = content[start+end+6:]
	}
	
	return keys, nil
}

// Copy 复制对象
func (cos *TencentCOSStorage) Copy(srcKey, dstKey string) error {
	if err := ValidateKey(srcKey); err != nil {
		return err
	}
	if err := ValidateKey(dstKey); err != nil {
		return err
	}
	
	headers := map[string]string{
		"x-cos-copy-source": fmt.Sprintf("%s.cos.%s.myqcloud.com/%s", cos.bucket, cos.region, srcKey),
	}
	
	resp, err := cos.makeRequest("PUT", dstKey, nil, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("COS error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// Move 移动对象
func (cos *TencentCOSStorage) Move(srcKey, dstKey string) error {
	if err := cos.Copy(srcKey, dstKey); err != nil {
		return err
	}
	return cos.Delete(srcKey)
}

// GetURL 获取访问URL
func (cos *TencentCOSStorage) GetURL(key string, expires time.Duration) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	
	// 生成预签名URL
	expireTime := time.Now().Add(expires).Unix()
	
	// 构建签名字符串
	stringToSign := fmt.Sprintf("GET\n\n\n%d\n/%s/%s", expireTime, cos.bucket, key)
	
	h := hmac.New(sha1.New, []byte(cos.secretKey))
	h.Write([]byte(stringToSign))
	signature := hex.EncodeToString(h.Sum(nil))
	
	// 构建URL
	params := url.Values{}
	params.Set("q-sign-algorithm", "sha1")
	params.Set("q-ak", cos.secretID)
	params.Set("q-sign-time", fmt.Sprintf("%d;%d", time.Now().Unix(), expireTime))
	params.Set("q-key-time", fmt.Sprintf("%d;%d", time.Now().Unix(), expireTime))
	params.Set("q-signature", signature)
	
	return fmt.Sprintf("%s?%s", cos.getObjectURL(key), params.Encode()), nil
}

// Size 获取对象大小
func (cos *TencentCOSStorage) Size(key string) (int64, error) {
	if err := ValidateKey(key); err != nil {
		return 0, err
	}
	
	resp, err := cos.makeRequest("HEAD", key, nil, nil)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return 0, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("COS error: %s", resp.Status)
	}
	
	contentLength := resp.Header.Get("Content-Length")
	if contentLength == "" {
		return 0, fmt.Errorf("content length not found")
	}
	
	var size int64
	fmt.Sscanf(contentLength, "%d", &size)
	
	return size, nil
}

// Close 关闭存储连接
func (cos *TencentCOSStorage) Close() error {
	return nil
}