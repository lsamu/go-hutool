package storageutil

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// QiniuKodoStorage 七牛云Kodo存储
type QiniuKodoStorage struct {
	endpoint    string
	bucket      string
	accessKey   string
	secretKey   string
	domain      string // 七牛云域名
	client      *http.Client
}

// NewQiniuKodoStorage 创建七牛云Kodo存储
func NewQiniuKodoStorage(endpoint, bucket, accessKey, secretKey, domain string) *QiniuKodoStorage {
	return &QiniuKodoStorage{
		endpoint:  strings.TrimSuffix(endpoint, "/"),
		bucket:    bucket,
		accessKey: accessKey,
		secretKey: secretKey,
		domain:    domain,
		client:    &http.Client{Timeout: 30 * time.Second},
	}
}

// getUploadToken 获取上传凭证
func (q *QiniuKodoStorage) getUploadToken(key string) string {
	// 构建上传策略
	policy := map[string]interface{}{
		"scope":    fmt.Sprintf("%s:%s", q.bucket, key),
		"deadline": time.Now().Add(time.Hour).Unix(),
	}
	
	policyBytes, _ := json.Marshal(policy)
	encodedPolicy := base64.URLEncoding.EncodeToString(policyBytes)
	
	// 生成签名
	h := hmac.New(sha1.New, []byte(q.secretKey))
	h.Write([]byte(encodedPolicy))
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))
	
	return fmt.Sprintf("%s:%s:%s", q.accessKey, signature, encodedPolicy)
}

// getManageToken 获取管理凭证
func (q *QiniuKodoStorage) getManageToken(method, path string) string {
	// 构建签名字符串
	signStr := fmt.Sprintf("%s %s\nHost: %s\n\n", method, path, "rs.qiniu.com")
	
	// 生成签名
	h := hmac.New(sha1.New, []byte(q.secretKey))
	h.Write([]byte(signStr))
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))
	
	return fmt.Sprintf("Qiniu %s:%s", q.accessKey, signature)
}

// Put 存储对象
func (q *QiniuKodoStorage) Put(key string, data []byte) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	// 获取上传凭证
	token := q.getUploadToken(key)
	
	// 构建表单数据
	var buf bytes.Buffer
	boundary := "----formdata-qiniu-go"
	
	// 写入token
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString("Content-Disposition: form-data; name=\"token\"\r\n\r\n")
	buf.WriteString(token)
	buf.WriteString("\r\n")
	
	// 写入key
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString("Content-Disposition: form-data; name=\"key\"\r\n\r\n")
	buf.WriteString(key)
	buf.WriteString("\r\n")
	
	// 写入文件数据
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString(fmt.Sprintf("Content-Disposition: form-data; name=\"file\"; filename=\"%s\"\r\n", key))
	buf.WriteString(fmt.Sprintf("Content-Type: %s\r\n\r\n", GetMimeType(key)))
	buf.Write(data)
	buf.WriteString("\r\n")
	buf.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	
	// 发送请求
	req, err := http.NewRequest("POST", "https://upload.qiniup.com", &buf)
	if err != nil {
		return err
	}
	
	req.Header.Set("Content-Type", fmt.Sprintf("multipart/form-data; boundary=%s", boundary))
	
	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("Qiniu error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// PutReader 从Reader存储对象
func (q *QiniuKodoStorage) PutReader(key string, reader io.Reader) error {
	data, err := ioutil.ReadAll(reader)
	if err != nil {
		return err
	}
	
	return q.Put(key, data)
}

// Get 获取对象
func (q *QiniuKodoStorage) Get(key string) ([]byte, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	// 构建下载URL
	downloadURL := fmt.Sprintf("http://%s/%s", q.domain, key)
	
	resp, err := q.client.Get(downloadURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("Qiniu error: %s - %s", resp.Status, string(body))
	}
	
	return ioutil.ReadAll(resp.Body)
}

// GetReader 获取对象Reader
func (q *QiniuKodoStorage) GetReader(key string) (io.ReadCloser, error) {
	if err := ValidateKey(key); err != nil {
		return nil, err
	}
	
	// 构建下载URL
	downloadURL := fmt.Sprintf("http://%s/%s", q.domain, key)
	
	resp, err := q.client.Get(downloadURL)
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
		return nil, fmt.Errorf("Qiniu error: %s - %s", resp.Status, string(body))
	}
	
	return resp.Body, nil
}

// Delete 删除对象
func (q *QiniuKodoStorage) Delete(key string) error {
	if err := ValidateKey(key); err != nil {
		return err
	}
	
	// 构建删除请求
	encodedKey := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", q.bucket, key)))
	path := fmt.Sprintf("/delete/%s", encodedKey)
	
	req, err := http.NewRequest("POST", fmt.Sprintf("https://rs.qiniu.com%s", path), nil)
	if err != nil {
		return err
	}
	
	// 设置授权头
	token := q.getManageToken("POST", path)
	req.Header.Set("Authorization", token)
	
	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("Qiniu error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// Exists 检查对象是否存在
func (q *QiniuKodoStorage) Exists(key string) (bool, error) {
	if err := ValidateKey(key); err != nil {
		return false, err
	}
	
	// 构建stat请求
	encodedKey := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", q.bucket, key)))
	path := fmt.Sprintf("/stat/%s", encodedKey)
	
	req, err := http.NewRequest("POST", fmt.Sprintf("https://rs.qiniu.com%s", path), nil)
	if err != nil {
		return false, err
	}
	
	// 设置授权头
	token := q.getManageToken("POST", path)
	req.Header.Set("Authorization", token)
	
	resp, err := q.client.Do(req)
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
	
	return false, fmt.Errorf("Qiniu error: %s", resp.Status)
}

// List 列出对象
func (q *QiniuKodoStorage) List(prefix string) ([]string, error) {
	// 构建列表请求
	params := url.Values{}
	params.Set("bucket", q.bucket)
	if prefix != "" {
		params.Set("prefix", prefix)
	}
	params.Set("limit", "1000")
	
	path := fmt.Sprintf("/list?%s", params.Encode())
	
	req, err := http.NewRequest("POST", fmt.Sprintf("https://rsf.qiniu.com%s", path), nil)
	if err != nil {
		return nil, err
	}
	
	// 设置授权头
	token := q.getManageToken("POST", path)
	req.Header.Set("Authorization", token)
	
	resp, err := q.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return nil, fmt.Errorf("Qiniu error: %s - %s", resp.Status, string(body))
	}
	
	// 解析响应
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var result struct {
		Items []struct {
			Key string `json:"key"`
		} `json:"items"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	
	var keys []string
	for _, item := range result.Items {
		keys = append(keys, item.Key)
	}
	
	return keys, nil
}

// Copy 复制对象
func (q *QiniuKodoStorage) Copy(srcKey, dstKey string) error {
	if err := ValidateKey(srcKey); err != nil {
		return err
	}
	if err := ValidateKey(dstKey); err != nil {
		return err
	}
	
	// 构建复制请求
	encodedSrc := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", q.bucket, srcKey)))
	encodedDst := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", q.bucket, dstKey)))
	path := fmt.Sprintf("/copy/%s/%s", encodedSrc, encodedDst)
	
	req, err := http.NewRequest("POST", fmt.Sprintf("https://rs.qiniu.com%s", path), nil)
	if err != nil {
		return err
	}
	
	// 设置授权头
	token := q.getManageToken("POST", path)
	req.Header.Set("Authorization", token)
	
	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("Qiniu error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// Move 移动对象
func (q *QiniuKodoStorage) Move(srcKey, dstKey string) error {
	if err := ValidateKey(srcKey); err != nil {
		return err
	}
	if err := ValidateKey(dstKey); err != nil {
		return err
	}
	
	// 构建移动请求
	encodedSrc := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", q.bucket, srcKey)))
	encodedDst := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", q.bucket, dstKey)))
	path := fmt.Sprintf("/move/%s/%s", encodedSrc, encodedDst)
	
	req, err := http.NewRequest("POST", fmt.Sprintf("https://rs.qiniu.com%s", path), nil)
	if err != nil {
		return err
	}
	
	// 设置授权头
	token := q.getManageToken("POST", path)
	req.Header.Set("Authorization", token)
	
	resp, err := q.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return fmt.Errorf("Qiniu error: %s - %s", resp.Status, string(body))
	}
	
	return nil
}

// GetURL 获取访问URL
func (q *QiniuKodoStorage) GetURL(key string, expires time.Duration) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	
	// 构建下载URL
	baseURL := fmt.Sprintf("http://%s/%s", q.domain, key)
	
	if expires <= 0 {
		return baseURL, nil
	}
	
	// 生成私有空间的下载凭证
	expireTime := time.Now().Add(expires).Unix()
	downloadURL := fmt.Sprintf("%s?e=%d", baseURL, expireTime)
	
	// 生成签名
	h := hmac.New(sha1.New, []byte(q.secretKey))
	h.Write([]byte(downloadURL))
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))
	
	return fmt.Sprintf("%s&token=%s:%s", downloadURL, q.accessKey, signature), nil
}

// Size 获取对象大小
func (q *QiniuKodoStorage) Size(key string) (int64, error) {
	if err := ValidateKey(key); err != nil {
		return 0, err
	}
	
	// 构建stat请求
	encodedKey := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", q.bucket, key)))
	path := fmt.Sprintf("/stat/%s", encodedKey)
	
	req, err := http.NewRequest("POST", fmt.Sprintf("https://rs.qiniu.com%s", path), nil)
	if err != nil {
		return 0, err
	}
	
	// 设置授权头
	token := q.getManageToken("POST", path)
	req.Header.Set("Authorization", token)
	
	resp, err := q.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return 0, fmt.Errorf("object not found: %s", key)
	}
	
	if resp.StatusCode != http.StatusOK {
		body, _ := ioutil.ReadAll(resp.Body)
		return 0, fmt.Errorf("Qiniu error: %s - %s", resp.Status, string(body))
	}
	
	// 解析响应
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	
	var result struct {
		Fsize int64 `json:"fsize"`
	}
	
	if err := json.Unmarshal(body, &result); err != nil {
		return 0, err
	}
	
	return result.Fsize, nil
}

// Close 关闭存储连接
func (q *QiniuKodoStorage) Close() error {
	return nil
}