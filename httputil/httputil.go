package httputil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// HTTPClient HTTP客户端配置
type HTTPClient struct {
	client  *http.Client
	headers map[string]string
	timeout time.Duration
}

// 默认客户端
var defaultClient = &HTTPClient{
	client:  &http.Client{Timeout: 15 * time.Second},
	headers: make(map[string]string),
	timeout: 15 * time.Second,
}

// HTTPResponse HTTP响应结构
type HTTPResponse struct {
	StatusCode int
	Headers    http.Header
	Body       []byte
	Error      error
}

// String 返回响应体字符串
func (r *HTTPResponse) String() string {
	if r.Error != nil {
		return ""
	}
	return string(r.Body)
}

// JSON 解析响应体为JSON
func (r *HTTPResponse) JSON(v interface{}) error {
	if r.Error != nil {
		return r.Error
	}
	return json.Unmarshal(r.Body, v)
}

// NewClient 创建新的HTTP客户端
func NewClient() *HTTPClient {
	return &HTTPClient{
		client:  &http.Client{Timeout: 15 * time.Second},
		headers: make(map[string]string),
		timeout: 15 * time.Second,
	}
}

// SetTimeout 设置超时时间
func (c *HTTPClient) SetTimeout(timeout time.Duration) *HTTPClient {
	c.timeout = timeout
	c.client.Timeout = timeout
	return c
}

// SetHeader 设置请求头
func (c *HTTPClient) SetHeader(key, value string) *HTTPClient {
	c.headers[key] = value
	return c
}

// SetHeaders 批量设置请求头
func (c *HTTPClient) SetHeaders(headers map[string]string) *HTTPClient {
	for k, v := range headers {
		c.headers[k] = v
	}
	return c
}

// doRequest 执行HTTP请求
func (c *HTTPClient) doRequest(method, url string, body io.Reader, contentType string) *HTTPResponse {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return &HTTPResponse{Error: err}
	}

	// 设置Content-Type
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	// 设置自定义头部
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return &HTTPResponse{Error: err}
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return &HTTPResponse{Error: err}
	}

	return &HTTPResponse{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Body:       bodyBytes,
	}
}

// Get GET请求
func (c *HTTPClient) Get(url string) *HTTPResponse {
	return c.doRequest("GET", url, nil, "")
}

// Post POST请求
func (c *HTTPClient) Post(url string, body io.Reader, contentType string) *HTTPResponse {
	return c.doRequest("POST", url, body, contentType)
}

// PostForm POST表单数据
func (c *HTTPClient) PostForm(url string, data url.Values) *HTTPResponse {
	return c.Post(url, strings.NewReader(data.Encode()), "application/x-www-form-urlencoded")
}

// PostJSON POST JSON数据
func (c *HTTPClient) PostJSON(url string, data interface{}) *HTTPResponse {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return &HTTPResponse{Error: err}
	}
	return c.Post(url, bytes.NewReader(jsonData), "application/json")
}

// Put PUT请求
func (c *HTTPClient) Put(url string, body io.Reader, contentType string) *HTTPResponse {
	return c.doRequest("PUT", url, body, contentType)
}

// PutJSON PUT JSON数据
func (c *HTTPClient) PutJSON(url string, data interface{}) *HTTPResponse {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return &HTTPResponse{Error: err}
	}
	return c.Put(url, bytes.NewReader(jsonData), "application/json")
}

// Delete DELETE请求
func (c *HTTPClient) Delete(url string) *HTTPResponse {
	return c.doRequest("DELETE", url, nil, "")
}

// Patch PATCH请求
func (c *HTTPClient) Patch(url string, body io.Reader, contentType string) *HTTPResponse {
	return c.doRequest("PATCH", url, body, contentType)
}

// Head HEAD请求
func (c *HTTPClient) Head(url string) *HTTPResponse {
	return c.doRequest("HEAD", url, nil, "")
}

// Options OPTIONS请求
func (c *HTTPClient) Options(url string) *HTTPResponse {
	return c.doRequest("OPTIONS", url, nil, "")
}
// Download 下载文件
func (c *HTTPClient) Download(url, filepath string) error {
	resp := c.Get(url)
	if resp.Error != nil {
		return resp.Error
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载失败，状态码: %d", resp.StatusCode)
	}

	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Write(resp.Body)
	return err
}

// DownloadWithProgress 带进度的文件下载
func (c *HTTPClient) DownloadWithProgress(url, filepath string, progressCallback func(downloaded, total int64)) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	// 设置自定义头部
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载失败，状态码: %d", resp.StatusCode)
	}

	file, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	// 获取文件大小
	total := resp.ContentLength
	downloaded := int64(0)

	// 创建缓冲区
	buffer := make([]byte, 32*1024) // 32KB缓冲区

	for {
		n, err := resp.Body.Read(buffer)
		if n > 0 {
			_, writeErr := file.Write(buffer[:n])
			if writeErr != nil {
				return writeErr
			}
			downloaded += int64(n)
			if progressCallback != nil {
				progressCallback(downloaded, total)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// Upload 上传文件
func (c *HTTPClient) Upload(url, fieldName, filename string) *HTTPResponse {
	file, err := os.Open(filename)
	if err != nil {
		return &HTTPResponse{Error: err}
	}
	defer file.Close()

	// 创建multipart writer
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 创建文件字段
	part, err := writer.CreateFormFile(fieldName, filepath.Base(filename))
	if err != nil {
		return &HTTPResponse{Error: err}
	}

	// 复制文件内容
	_, err = io.Copy(part, file)
	if err != nil {
		return &HTTPResponse{Error: err}
	}

	// 关闭writer
	err = writer.Close()
	if err != nil {
		return &HTTPResponse{Error: err}
	}

	return c.Post(url, body, writer.FormDataContentType())
}

// UploadWithFields 上传文件并附加表单字段
func (c *HTTPClient) UploadWithFields(url, fieldName, filename string, fields map[string]string) *HTTPResponse {
	file, err := os.Open(filename)
	if err != nil {
		return &HTTPResponse{Error: err}
	}
	defer file.Close()

	// 创建multipart writer
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// 添加表单字段
	for key, value := range fields {
		err = writer.WriteField(key, value)
		if err != nil {
			return &HTTPResponse{Error: err}
		}
	}

	// 创建文件字段
	part, err := writer.CreateFormFile(fieldName, filepath.Base(filename))
	if err != nil {
		return &HTTPResponse{Error: err}
	}

	// 复制文件内容
	_, err = io.Copy(part, file)
	if err != nil {
		return &HTTPResponse{Error: err}
	}

	// 关闭writer
	err = writer.Close()
	if err != nil {
		return &HTTPResponse{Error: err}
	}

	return c.Post(url, body, writer.FormDataContentType())
}

// 全局便捷函数，使用默认客户端

// Get 全局GET请求
func Get(url string) *HTTPResponse {
	return defaultClient.Get(url)
}

// Post 全局POST请求
func Post(url string, body io.Reader, contentType string) *HTTPResponse {
	return defaultClient.Post(url, body, contentType)
}

// PostForm 全局POST表单
func PostForm(url string, data url.Values) *HTTPResponse {
	return defaultClient.PostForm(url, data)
}

// PostJSON 全局POST JSON
func PostJSON(url string, data interface{}) *HTTPResponse {
	return defaultClient.PostJSON(url, data)
}

// Put 全局PUT请求
func Put(url string, body io.Reader, contentType string) *HTTPResponse {
	return defaultClient.Put(url, body, contentType)
}

// PutJSON 全局PUT JSON
func PutJSON(url string, data interface{}) *HTTPResponse {
	return defaultClient.PutJSON(url, data)
}

// Delete 全局DELETE请求
func Delete(url string) *HTTPResponse {
	return defaultClient.Delete(url)
}

// Download 全局文件下载
func Download(url, filepath string) error {
	return defaultClient.Download(url, filepath)
}

// Upload 全局文件上传
func Upload(url, fieldName, filename string) *HTTPResponse {
	return defaultClient.Upload(url, fieldName, filename)
}

// SetTimeout 设置全局超时
func SetTimeout(timeout time.Duration) {
	defaultClient.SetTimeout(timeout)
}

// SetHeader 设置全局请求头
func SetHeader(key, value string) {
	defaultClient.SetHeader(key, value)
}

// SetHeaders 批量设置全局请求头
func SetHeaders(headers map[string]string) {
	defaultClient.SetHeaders(headers)
}

// IsURL 判断字符串是否为有效URL
func IsURL(str string) bool {
	u, err := url.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}

// BuildURL 构建URL
func BuildURL(baseURL string, params map[string]string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}

	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()

	return u.String(), nil
}

// 保持向后兼容的简单函数
func GetSimple(url string) string {
	resp := Get(url)
	if resp.Error != nil {
		return ""
	}
	return resp.String()
}

func PostJSONSimple(url string, body []byte) string {
	resp := PostJSON(url, json.RawMessage(body))
	if resp.Error != nil {
		return ""
	}
	return resp.String()
}