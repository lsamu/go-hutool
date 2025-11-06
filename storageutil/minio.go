package storageutil

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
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

// MinIOStorage MinIO对象存储
type MinIOStorage struct {
	endpoint  string
	bucket    string
	accessKey string
	secretKey string
	region    string
	secure    bool
	client    *http.Client
}

// NewMinIOStorage 创建MinIO存储
func NewMinIOStorage(endpoint, bucket, accessKey, secretKey, region string, secure bool) *MinIOStorage {
	return &MinIOStorage{
		endpoint:  strings.TrimSuffix(endpoint, "/"),
		bucket:    bucket,
		accessKey: accessKey,
		secretKey: secretKey,
		region:    region,
		secure:    secure,
		client:    &http.Client{Timeout: 30 * time.Second},
	}
}

// getObjectURL 获取对象URL
func (m *MinIOStorage) getObjectURL(key string) string {
	scheme := "http"
	if m.secure {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s/%s", scheme, m.endpoint, m.bucket, key)
}

// getBucketURL 获取存储桶URL
func (m *MinIOStorage) getBucketURL() string {
	scheme := "http"
	if m.secure {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s/%s", scheme, m.endpoint, m.bucket)
}

// signRequestV4 AWS Signature Version 4签名
func (m *MinIOStorage) signRequestV4(method, key string, headers map[string]string, body []byte) string {
	now := time.Now().UTC()
	
	// 日期格式
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	
	// 设置必要的头部
	if headers == nil {
		headers = make(map[string]string)
	}
	headers["Host"] = m.endpoint
	headers["X-Amz-Date"] = amzDate
	
	// 1. 创建规范请求
	canonicalURI := fmt.Sprintf("/%s/%s", m.bucket, key)
	canonicalQueryString := ""
	
	// 规范头部
	var headerKeys []string
	var headerPairs []string
	for k, v := range headers {
		lowerKey := strings.ToLower(k)
		headerKeys = append(headerKeys, lowerKey)
		headerPairs = append(headerPairs, fmt.Sprintf("%s:%s", lowerKey, strings.TrimSpace(v)))
	}
	sort.Strings(headerKeys)
	sort.Strings(headerPairs)
	
	canonicalHeaders := strings.Join(headerPairs, "\n") + "\n"
	signedHeaders := strings.Join(headerKeys, ";")
	
	// 请求体哈希
	h := sha256.New()
	if body != nil {
		h.Write(body)
	}
	payloadHash := hex.EncodeToString(h.Sum(nil))
	
	// 规范请求
	canonicalRequest := fmt.Sprintf("%s\n%s\n%s\n%s\n%s\n%s",
		method, canonicalURI, canonicalQueryString, canonicalHeaders, signedHeaders, payloadHash)
	
	// 2. 创建待签名字符串
	algorithm := "AWS4-HMAC-SHA256"
	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, m.region)
	
	h = sha256.New()
	h.Write([]byte(canonicalRequest))
	canonicalRequestHash := hex.EncodeToString(h.Sum(nil))
	
	stringToSign := fmt.Sprintf("%s\n%s\n%s\n%s",
		algorithm, amzDate, credentialScope, canonicalRequestHash)
	
	// 3. 计算签名
	kDate := hmacSHA256([]byte("AWS4"+m.secretKey), dateStamp)
	kRegion := hmacSHA256(kDate, m.region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))
	
	// 4. 构建授权头
	authorization := fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		algorithm, m.accessKey, credentialScope, signedHeaders, signature)
	
	return authorization
}

// hmacSHA256 HMAC-SHA256哈希
func hmacSHA256(key []byte, data string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return h.Sum(nil)
}

// makeRequest 发送请求
func (m *MinIOStorage) makeRequest(method, key string, body []byte, headers map[string]string) (*http.Response, error) {
	url := m.getObjectURL(key)
	
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, err
	}
	
	// 设置头部
	if headers != nil {
		for k, v := range headers {
			req.Header.Set(k, v)
		}
	}
	
	// 签名请求
	auth := m.signRequestV4(method, key, headers, body)
	req.Header.Set("Authorization", auth)
	
	return m.client.Do(req)
}

// Put 存储对象
func (m *MinIOStorage) Put(key string, data []byte) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	headers := map[string]string{
		"Content-Type":   GetMimeType(key),
		"Content-Length": fmt.Sprintf("%d", len(data)),
	}
	
	resp, err := m.makeRequest("PUT", key, data, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("MinIO error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// PutReader 从Reader存储对象
func (m *MinIOStorage) PutReader(key string, reader io.Reader) error {
	data, err := ioutil.ReadAll(reader)
	if err != nil {
		return err
	}
	
	return m.Put(key, data)
}

// Get 获取对象
func (m *MinIOStorage) Get(key string) ([]byte, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	resp, err := m.makeRequest("GET", key, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("MinIO error: %s - %s", resp.Status, string(body))
	}
	
	return ioutil.ReadAll(resp.Body)
}

// GetReader 获取对象Reader
func (m *MinIOStorage) GetReader(key string) (io.ReadCloser, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	resp, err := m.makeRequest("GET", key, nil, nil)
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
		return nil, fmt.Errorf("MinIO error: %s - %s", resp.Status, string(body))
	}
	
	return resp.Body, nil
}

// Delete 删除对象
func (m *MinIOStorage) Delete(key string) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	resp, err := m.makeRequest("DELETE", key, nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotFound {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("MinIO error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// Exists 检查对象是否存在
func (m *MinIOStorage) Exists(key string) (bool, error) {
	if err := ValidateKey(key); err != nil {
		return false, err
	}
	
	resp, err := m.makeRequest("HEAD", key, nil, nil)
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
	
	return false, fmt.Errorf("MinIO error: %s", resp.Status)
}

// List 列出对象
func (m *MinIOStorage) List(prefix string) ([]string, error) {
	// 构建列表请求URL
	listURL := m.getBucketURL()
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
		"Host": m.endpoint,
	}
	
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	
	auth := m.signRequestV4("GET", "", headers, nil)
	req.Header.Set("Authorization", auth)
	
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("MinIO error: %s - %s", resp.Status, string(body))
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
func (m *MinIOStorage) Copy(srcKey, dstKey string) error {
	if err := ValidateKey(srcKey); err != nil {
		return err
	}
	if err := ValidateKey(dstKey); err != nil {
		return err
	}
	
	headers := map[string]string{
		"x-amz-copy-source": fmt.Sprintf("/%s/%s", m.bucket, srcKey),
	}
	
	resp, err := m.makeRequest("PUT", dstKey, nil, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("MinIO error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// Move 移动对象
func (m *MinIOStorage) Move(srcKey, dstKey string) error {
	if err := m.Copy(srcKey, dstKey); err != nil {
		return err
	}
	return m.Delete(srcKey)
}

// GetURL 获取访问URL
func (m *MinIOStorage) GetURL(key string, expires time.Duration) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	
	if expires <= 0 {
		return m.getObjectURL(key), nil
	}
	
	// 构建查询参数
	params := url.Values{}
	params.Set("X-Amz-Algorithm", "AWS4-HMAC-SHA256")
	params.Set("X-Amz-Credential", fmt.Sprintf("%s/%s/%s/s3/aws4_request", 
		m.accessKey, time.Now().UTC().Format("20060102"), m.region))
	params.Set("X-Amz-Date", time.Now().UTC().Format("20060102T150405Z"))
	params.Set("X-Amz-Expires", fmt.Sprintf("%d", int(expires.Seconds())))
	params.Set("X-Amz-SignedHeaders", "host")
	
	// 构建签名（简化实现）
	baseURL := m.getObjectURL(key)
	return fmt.Sprintf("%s?%s", baseURL, params.Encode()), nil
}

// Size 获取对象大小
func (m *MinIOStorage) Size(key string) (int64, error) {
	if err := ValidateKey(key); err != nil {
		return 0, err
	}
	
	resp, err := m.makeRequest("HEAD", key, nil, nil)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return 0, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("MinIO error: %s", resp.Status)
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
func (m *MinIOStorage) Close() error {
	return nil
}