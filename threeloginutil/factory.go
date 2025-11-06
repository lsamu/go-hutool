package threeloginutil

import (
	"fmt"
	"sync"
)

// LoginFactory 登录工厂
type LoginFactory struct {
	clients map[LoginProvider]LoginClient
	mu      sync.RWMutex
}

// NewLoginFactory 创建登录工厂
func NewLoginFactory() *LoginFactory {
	return &LoginFactory{
		clients: make(map[LoginProvider]LoginClient),
	}
}

// RegisterWeChat 注册微信登录客户端
func (f *LoginFactory) RegisterWeChat(config *WeChatConfig) error {
	client := NewWeChatClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[WeChat] = client
	
	return nil
}

// RegisterQQ 注册QQ登录客户端
func (f *LoginFactory) RegisterQQ(config *QQConfig) error {
	client := NewQQClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[QQ] = client
	
	return nil
}

// RegisterGitHub 注册GitHub登录客户端
func (f *LoginFactory) RegisterGitHub(config *GitHubConfig) error {
	client := NewGitHubClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[GitHub] = client
	
	return nil
}

// RegisterGoogle 注册Google登录客户端
func (f *LoginFactory) RegisterGoogle(config *GoogleConfig) error {
	client := NewGoogleClient(config)
	
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[Google] = client
	
	return nil
}

// RegisterClient 注册自定义客户端
func (f *LoginFactory) RegisterClient(provider LoginProvider, client LoginClient) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clients[provider] = client
}

// GetClient 获取登录客户端
func (f *LoginFactory) GetClient(provider LoginProvider) (LoginClient, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	
	client, exists := f.clients[provider]
	if !exists {
		return nil, fmt.Errorf("未注册的登录提供商: %s", provider)
	}
	
	return client, nil
}

// GetSupportedProviders 获取支持的登录提供商列表
func (f *LoginFactory) GetSupportedProviders() []LoginProvider {
	f.mu.RLock()
	defer f.mu.RUnlock()
	
	providers := make([]LoginProvider, 0, len(f.clients))
	for provider := range f.clients {
		providers = append(providers, provider)
	}
	
	return providers
}

// GetAuthURL 获取授权URL
func (f *LoginFactory) GetAuthURL(provider LoginProvider, req *LoginRequest) (*LoginResponse, error) {
	client, err := f.GetClient(provider)
	if err != nil {
		return nil, err
	}
	
	return client.GetAuthURL(req)
}

// GetAccessToken 获取访问令牌
func (f *LoginFactory) GetAccessToken(provider LoginProvider, req *TokenRequest) (*TokenResponse, error) {
	client, err := f.GetClient(provider)
	if err != nil {
		return nil, err
	}
	
	return client.GetAccessToken(req)
}

// RefreshToken 刷新令牌
func (f *LoginFactory) RefreshToken(provider LoginProvider, refreshToken string) (*TokenResponse, error) {
	client, err := f.GetClient(provider)
	if err != nil {
		return nil, err
	}
	
	return client.RefreshToken(refreshToken)
}

// GetUserInfo 获取用户信息
func (f *LoginFactory) GetUserInfo(provider LoginProvider, accessToken, openID string) (*UserInfo, error) {
	client, err := f.GetClient(provider)
	if err != nil {
		return nil, err
	}
	
	return client.GetUserInfo(accessToken, openID)
}

// LoginManager 登录管理器
type LoginManager struct {
	factory *LoginFactory
	logger  LoginLogger
}

// LoginLogger 登录日志接口
type LoginLogger interface {
	LogAuth(provider LoginProvider, req *LoginRequest, resp *LoginResponse, err error)
	LogToken(provider LoginProvider, req *TokenRequest, resp *TokenResponse, err error)
	LogUserInfo(provider LoginProvider, userInfo *UserInfo, err error)
}

// DefaultLoginLogger 默认登录日志实现
type DefaultLoginLogger struct{}

// LogAuth 记录授权日志
func (l *DefaultLoginLogger) LogAuth(provider LoginProvider, req *LoginRequest, resp *LoginResponse, err error) {
	if err != nil {
		fmt.Printf("授权失败: Provider=%s, Error=%v\n", provider, err)
	} else {
		fmt.Printf("授权成功: Provider=%s, State=%s\n", provider, resp.State)
	}
}

// LogToken 记录令牌日志
func (l *DefaultLoginLogger) LogToken(provider LoginProvider, req *TokenRequest, resp *TokenResponse, err error) {
	if err != nil {
		fmt.Printf("获取令牌失败: Provider=%s, Error=%v\n", provider, err)
	} else {
		fmt.Printf("获取令牌成功: Provider=%s, OpenID=%s\n", provider, resp.OpenID)
	}
}

// LogUserInfo 记录用户信息日志
func (l *DefaultLoginLogger) LogUserInfo(provider LoginProvider, userInfo *UserInfo, err error) {
	if err != nil {
		fmt.Printf("获取用户信息失败: Provider=%s, Error=%v\n", provider, err)
	} else {
		fmt.Printf("获取用户信息成功: Provider=%s, Nickname=%s\n", provider, userInfo.Nickname)
	}
}

// NewLoginManager 创建登录管理器
func NewLoginManager() *LoginManager {
	return &LoginManager{
		factory: NewLoginFactory(),
		logger:  &DefaultLoginLogger{},
	}
}

// SetLogger 设置日志记录器
func (m *LoginManager) SetLogger(logger LoginLogger) {
	m.logger = logger
}

// GetFactory 获取登录工厂
func (m *LoginManager) GetFactory() *LoginFactory {
	return m.factory
}

// GetAuthURL 获取授权URL（带日志）
func (m *LoginManager) GetAuthURL(provider LoginProvider, req *LoginRequest) (*LoginResponse, error) {
	resp, err := m.factory.GetAuthURL(provider, req)
	m.logger.LogAuth(provider, req, resp, err)
	return resp, err
}

// GetAccessToken 获取访问令牌（带日志）
func (m *LoginManager) GetAccessToken(provider LoginProvider, req *TokenRequest) (*TokenResponse, error) {
	resp, err := m.factory.GetAccessToken(provider, req)
	m.logger.LogToken(provider, req, resp, err)
	return resp, err
}

// RefreshToken 刷新令牌（带日志）
func (m *LoginManager) RefreshToken(provider LoginProvider, refreshToken string) (*TokenResponse, error) {
	return m.factory.RefreshToken(provider, refreshToken)
}

// GetUserInfo 获取用户信息（带日志）
func (m *LoginManager) GetUserInfo(provider LoginProvider, accessToken, openID string) (*UserInfo, error) {
	userInfo, err := m.factory.GetUserInfo(provider, accessToken, openID)
	m.logger.LogUserInfo(provider, userInfo, err)
	return userInfo, err
}

// 全局默认登录管理器
var defaultManager = NewLoginManager()

// 全局便捷函数

// RegisterWeChat 注册微信登录
func RegisterWeChat(config *WeChatConfig) error {
	return defaultManager.factory.RegisterWeChat(config)
}

// RegisterQQ 注册QQ登录
func RegisterQQ(config *QQConfig) error {
	return defaultManager.factory.RegisterQQ(config)
}

// RegisterGitHub 注册GitHub登录
func RegisterGitHub(config *GitHubConfig) error {
	return defaultManager.factory.RegisterGitHub(config)
}

// RegisterGoogle 注册Google登录
func RegisterGoogle(config *GoogleConfig) error {
	return defaultManager.factory.RegisterGoogle(config)
}

// GetAuthURL 获取授权URL
func GetAuthURL(provider LoginProvider, req *LoginRequest) (*LoginResponse, error) {
	return defaultManager.GetAuthURL(provider, req)
}

// GetAccessToken 获取访问令牌
func GetAccessToken(provider LoginProvider, req *TokenRequest) (*TokenResponse, error) {
	return defaultManager.GetAccessToken(provider, req)
}

// RefreshToken 刷新令牌
func RefreshToken(provider LoginProvider, refreshToken string) (*TokenResponse, error) {
	return defaultManager.RefreshToken(provider, refreshToken)
}

// GetUserInfo 获取用户信息
func GetUserInfo(provider LoginProvider, accessToken, openID string) (*UserInfo, error) {
	return defaultManager.GetUserInfo(provider, accessToken, openID)
}

// GetSupportedProviders 获取支持的登录提供商
func GetSupportedProviders() []LoginProvider {
	return defaultManager.factory.GetSupportedProviders()
}

// SetLogger 设置全局日志记录器
func SetLogger(logger LoginLogger) {
	defaultManager.SetLogger(logger)
}

// LoginFlow 完整登录流程辅助函数
type LoginFlow struct {
	Provider    LoginProvider
	RedirectURI string
	Scopes      []LoginScope
}

// NewLoginFlow 创建登录流程
func NewLoginFlow(provider LoginProvider, redirectURI string, scopes []LoginScope) *LoginFlow {
	return &LoginFlow{
		Provider:    provider,
		RedirectURI: redirectURI,
		Scopes:      scopes,
	}
}

// StartAuth 开始授权
func (lf *LoginFlow) StartAuth() (*LoginResponse, error) {
	req := &LoginRequest{
		Provider:    lf.Provider,
		State:       GenerateState(),
		Scopes:      lf.Scopes,
		RedirectURI: lf.RedirectURI,
	}
	
	return GetAuthURL(lf.Provider, req)
}

// HandleCallback 处理回调
func (lf *LoginFlow) HandleCallback(callbackURL string) (*UserInfo, error) {
	// 解析回调参数
	params, err := ParseCallback(callbackURL)
	if err != nil {
		return nil, err
	}
	
	code := params["code"]
	if code == "" {
		return nil, fmt.Errorf("授权码为空")
	}
	
	// 获取访问令牌
	tokenReq := &TokenRequest{
		Provider:    lf.Provider,
		Code:        code,
		State:       params["state"],
		RedirectURI: lf.RedirectURI,
	}
	
	tokenResp, err := GetAccessToken(lf.Provider, tokenReq)
	if err != nil {
		return nil, err
	}
	
	if !tokenResp.Success {
		return nil, fmt.Errorf("获取令牌失败: %s", tokenResp.Error)
	}
	
	// 获取用户信息
	return GetUserInfo(lf.Provider, tokenResp.AccessToken, tokenResp.OpenID)
}