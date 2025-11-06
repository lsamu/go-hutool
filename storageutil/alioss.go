package storageutil

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// AliOSSStorage 阿里云OSS存储
type AliOSSStorage struct {
	endpoint  string
	bucket    string
	accessKey string
	secretKey string
	client    *http.Client
}

// NewAliOSSStorage 创建阿里云OSS存储
func NewAliOSSStorage(endpoint, bucket, accessKey, secretKey string) *AliOSSStorage {
	return &AliOSSStorage{
		endpoint:  strings.TrimSuffix(endpoint, "/"),
		bucket:    bucket,
		accessKey: accessKey,
		secretKey: secretKey,
		client:    &http.Client{Timeout: 30 * time.Second},
	}
}

// getObjectURL 获取对象URL
func (oss *AliOSSStorage) getObjectURL(key string) string {
	return fmt.Sprintf("%s/%s", oss.endpoint, key)
}

// getBucketURL 获取存储桶URL
func (oss *AliOSSStorage) getBucketURL() string {
	return oss.endpoint
}

// signRequest 签名请求
func (oss *AliOSSStorage) signRequest(method, key string, headers map[string]string) string {
	// 构建签名字符串
	var signParts []string
	
	// HTTP方法
	signParts = append(signParts, method)
	
	// Content-MD5
	contentMD5 := headers["Content-MD5"]
	signParts = append(signParts, contentMD5)
	
	// Content-Type
	contentType := headers["Content-Type"]
	signParts = append(signParts, contentType)
	
	// Date
	date := headers["Date"]
	signParts = append(signParts, date)
	
	// OSS Headers
	var ossHeaders []string
	for k, v := range headers {
		if strings.HasPrefix(strings.ToLower(k), "x-oss-") {
			ossHeaders = append(ossHeaders, fmt.Sprintf("%s:%s", strings.ToLower(k), v))
		}
	}
	sort.Strings(ossHeaders)
	if len(ossHeaders) > 0 {
		signParts = append(signParts, strings.Join(ossHeaders, "\n"))
	} else {
		signParts = append(signParts, "")
	}
	
	// Resource
	resource := fmt.Sprintf("/%s/%s", oss.bucket, key)
	signParts = append(signParts, resource)
	
	// 生成签名
	stringToSign := strings.Join(signParts, "\n")
	h := hmac.New(sha1.New, []byte(oss.secretKey))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	
	return fmt.Sprintf("OSS %s:%s", oss.accessKey, signature)
}

// makeRequest 发送请求
func (oss *AliOSSStorage) makeRequest(method, key string, body io.Reader, headers map[string]string) (*http.Response, error) {
	url := oss.getObjectURL(key)
	
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	
	// 设置默认头部
	if headers == nil {
		headers = make(map[string]string)
	}
	
	if _, ok := headers["Date"]; !ok {
		headers["Date"] = time.Now().UTC().Format(http.TimeFormat)
	}
	
	// 设置头部
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	
	// 签名请求
	auth := oss.signRequest(method, key, headers)
	req.Header.Set("Authorization", auth)
	
	return oss.client.Do(req)
}

// Put 存储对象
func (oss *AliOSSStorage) Put(key string, data []byte) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	headers := map[string]string{
		"Content-Type":   GetMimeType(key),
		"Content-Length": fmt.Sprintf("%d", len(data)),
	}
	
	resp, err := oss.makeRequest("PUT", key, bytes.NewReader(data), headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("OSS error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// PutReader 从Reader存储对象
func (oss *AliOSSStorage) PutReader(key string, reader io.Reader) error {
	data, err := ioutil.ReadAll(reader)
	if err != nil {
		return err
	}
	
	return oss.Put(key, data)
}

// Get 获取对象
func (oss *AliOSSStorage) Get(key string) ([]byte, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	resp, err := oss.makeRequest("GET", key, nil, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("OSS error: %s - %s", resp.Status, string(body))
	}
	
	return ioutil.ReadAll(resp.Body)
}

// GetReader 获取对象Reader
func (oss *AliOSSStorage) GetReader(key string) (io.ReadCloser, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	resp, err := oss.makeRequest("GET", key, nil, nil)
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
		return nil, fmt.Errorf("OSS error: %s - %s", resp.Status, string(body))
	}
	
	return resp.Body, nil
}

// Delete 删除对象
func (oss *AliOSSStorage) Delete(key string) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	resp, err := oss.makeRequest("DELETE", key, nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotFound {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("OSS error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// Exists 检查对象是否存在
func (oss *AliOSSStorage) Exists(key string) (bool, error) {
	if err := ValidateKey(key); err != nil {
		return false, err
	}
	
	resp, err := oss.makeRequest("HEAD", key, nil, nil)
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
	
	return false, fmt.Errorf("OSS error: %s", resp.Status)
}

// List 列出对象
func (oss *AliOSSStorage) List(prefix string) ([]string, error) {
	// 构建列表请求URL
	listURL := oss.getBucketURL()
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
		"Date": time.Now().UTC().Format(http.TimeFormat),
	}
	
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	
	auth := oss.signRequest("GET", "", headers)
	req.Header.Set("Authorization", auth)
	
	resp, err := oss.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("OSS error: %s - %s", resp.Status, string(body))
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
func (oss *AliOSSStorage) Copy(srcKey, dstKey string) error {
	if err := ValidateKey(srcKey); err != nil {
		return err
	}
	if err := ValidateKey(dstKey); err != nil {
		return err
	}
	
	headers := map[string]string{
		"x-oss-copy-source": fmt.Sprintf("/%s/%s", oss.bucket, srcKey),
	}
	
	resp, err := oss.makeRequest("PUT", dstKey, nil, headers)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("OSS error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// Move 移动对象
func (oss *AliOSSStorage) Move(srcKey, dstKey string) error {
	if err := oss.Copy(srcKey, dstKey); err != nil {
		return err
	}
	return oss.Delete(srcKey)
}

// GetURL 获取访问URL
func (oss *AliOSSStorage) GetURL(key string, expires time.Duration) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	
	// 生成预签名URL
	expireTime := time.Now().Add(expires).Unix()
	
	// 构建签名字符串
	stringToSign := fmt.Sprintf("GET\n\n\n%d\n/%s/%s", expireTime, oss.bucket, key)
	
	h := hmac.New(sha1.New, []byte(oss.secretKey))
	h.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(h.Sum(nil))
	
	// 构建URL
	params := url.Values{}
	params.Set("OSSAccessKeyId", oss.accessKey)
	params.Set("Expires", fmt.Sprintf("%d", expireTime))
	params.Set("Signature", signature)
	
	return fmt.Sprintf("%s?%s", oss.getObjectURL(key), params.Encode()), nil
}

// Size 获取对象大小
func (oss *AliOSSStorage) Size(key string) (int64, error) {
	if err := ValidateKey(key); err != nil {
		return 0, err
	}
	
	resp, err := oss.makeRequest("HEAD", key, nil, nil)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return 0, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("OSS error: %s", resp.Status)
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
func (oss *AliOSSStorage) Close() error {
	return nil
}