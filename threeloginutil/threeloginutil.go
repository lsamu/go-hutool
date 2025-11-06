package threeloginutil

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

// LoginProvider 登录提供商枚举
type LoginProvider string

const (
	// 国内登录
	WeChat     LoginProvider = "wechat"     // 微信登录
	QQ         LoginProvider = "qq"         // QQ登录
	Weibo      LoginProvider = "weibo"      // 微博登录
	Alipay     LoginProvider = "alipay"     // 支付宝登录
	Baidu      LoginProvider = "baidu"      // 百度登录
	Douyin     LoginProvider = "douyin"     // 抖音登录
	Taobao     LoginProvider = "taobao"     // 淘宝登录
	
	// 国外登录
	Google     LoginProvider = "google"     // Google登录
	Facebook   LoginProvider = "facebook"   // Facebook登录
	GitHub     LoginProvider = "github"     // GitHub登录
	Twitter    LoginProvider = "twitter"    // Twitter登录
	LinkedIn   LoginProvider = "linkedin"   // LinkedIn登录
	Microsoft  LoginProvider = "microsoft"  // Microsoft登录
	Apple      LoginProvider = "apple"      // Apple登录
	Discord    LoginProvider = "discord"    // Discord登录
)

// LoginScope 登录权限范围
type LoginScope string

const (
	// 基础权限
	ScopeBasic    LoginScope = "basic"    // 基础信息
	ScopeProfile  LoginScope = "profile"  // 个人资料
	ScopeEmail    LoginScope = "email"    // 邮箱
	ScopePhone    LoginScope = "phone"    // 手机号
	ScopeAvatar   LoginScope = "avatar"   // 头像
	
	// 扩展权限
	ScopeFriends  LoginScope = "friends"  // 好友列表
	ScopeContacts LoginScope = "contacts" // 联系人
	ScopeLocation LoginScope = "location" // 位置信息
	ScopeWrite    LoginScope = "write"    // 写入权限
)

// Gender 性别枚举
type Gender string

const (
	GenderUnknown Gender = "unknown" // 未知
	GenderMale    Gender = "male"    // 男性
	GenderFemale  Gender = "female"  // 女性
)

// LoginConfig 登录配置
type LoginConfig struct {
	Provider     LoginProvider `json:"provider"`      // 登录提供商
	AppID        string        `json:"app_id"`        // 应用ID
	AppSecret    string        `json:"app_secret"`    // 应用密钥
	ClientID     string        `json:"client_id"`     // 客户端ID
	ClientSecret string        `json:"client_secret"` // 客户端密钥
	RedirectURI  string        `json:"redirect_uri"`  // 重定向URI
	Scopes       []LoginScope  `json:"scopes"`        // 权限范围
	Sandbox      bool          `json:"sandbox"`       // 是否沙箱环境
	Extra        map[string]string `json:"extra"`     // 额外配置
}

// LoginRequest 登录请求
type LoginRequest struct {
	Provider    LoginProvider `json:"provider"`     // 登录提供商
	State       string        `json:"state"`        // 状态参数
	Scopes      []LoginScope  `json:"scopes"`       // 权限范围
	RedirectURI string        `json:"redirect_uri"` // 重定向URI
	Extra       map[string]string `json:"extra"`    // 额外参数
}

// LoginResponse 登录响应
type LoginResponse struct {
	Success     bool              `json:"success"`      // 是否成功
	AuthURL     string            `json:"auth_url"`     // 授权URL
	State       string            `json:"state"`        // 状态参数
	Error       string            `json:"error"`        // 错误信息
	Extra       map[string]string `json:"extra"`        // 额外数据
}

// TokenRequest 令牌请求
type TokenRequest struct {
	Provider     LoginProvider `json:"provider"`      // 登录提供商
	Code         string        `json:"code"`          // 授权码
	State        string        `json:"state"`         // 状态参数
	RedirectURI  string        `json:"redirect_uri"`  // 重定向URI
}

// TokenResponse 令牌响应
type TokenResponse struct {
	Success      bool              `json:"success"`       // 是否成功
	AccessToken  string            `json:"access_token"`  // 访问令牌
	RefreshToken string            `json:"refresh_token"` // 刷新令牌
	ExpiresIn    int64             `json:"expires_in"`    // 过期时间(秒)
	TokenType    string            `json:"token_type"`    // 令牌类型
	Scope        string            `json:"scope"`         // 权限范围
	OpenID       string            `json:"openid"`        // 用户唯一标识
	UnionID      string            `json:"unionid"`       // 联合ID
	Error        string            `json:"error"`         // 错误信息
	ErrorDesc    string            `json:"error_description"` // 错误描述
	Extra        map[string]string `json:"extra"`         // 额外数据
}

// UserInfo 用户信息
type UserInfo struct {
	Provider     LoginProvider `json:"provider"`      // 登录提供商
	OpenID       string        `json:"openid"`        // 用户唯一标识
	UnionID      string        `json:"unionid"`       // 联合ID
	Nickname     string        `json:"nickname"`      // 昵称
	RealName     string        `json:"real_name"`     // 真实姓名
	Avatar       string        `json:"avatar"`        // 头像URL
	Gender       Gender        `json:"gender"`        // 性别
	Country      string        `json:"country"`       // 国家
	Province     string        `json:"province"`      // 省份
	City         string        `json:"city"`          // 城市
	Language     string        `json:"language"`      // 语言
	Email        string        `json:"email"`         // 邮箱
	Phone        string        `json:"phone"`         // 手机号
	Birthday     *time.Time    `json:"birthday"`      // 生日
	Location     string        `json:"location"`      // 位置
	Bio          string        `json:"bio"`           // 个人简介
	Website      string        `json:"website"`       // 个人网站
	Company      string        `json:"company"`       // 公司
	Verified     bool          `json:"verified"`      // 是否认证
	FollowersCount int         `json:"followers_count"` // 粉丝数
	FollowingCount int         `json:"following_count"` // 关注数
	CreatedAt    *time.Time    `json:"created_at"`    // 创建时间
	UpdatedAt    *time.Time    `json:"updated_at"`    // 更新时间
	RawData      map[string]interface{} `json:"raw_data"` // 原始数据
	Extra        map[string]string `json:"extra"`      // 额外数据
}

// LoginClient 登录客户端接口
type LoginClient interface {
	// GetAuthURL 获取授权URL
	GetAuthURL(req *LoginRequest) (*LoginResponse, error)
	
	// GetAccessToken 获取访问令牌
	GetAccessToken(req *TokenRequest) (*TokenResponse, error)
	
	// RefreshToken 刷新令牌
	RefreshToken(refreshToken string) (*TokenResponse, error)
	
	// GetUserInfo 获取用户信息
	GetUserInfo(accessToken, openID string) (*UserInfo, error)
	
	// GetProvider 获取登录提供商
	GetProvider() LoginProvider
}

// BaseClient 基础登录客户端
type BaseClient struct {
	Config *LoginConfig
}

// NewBaseClient 创建基础客户端
func NewBaseClient(config *LoginConfig) *BaseClient {
	return &BaseClient{Config: config}
}

// GetProvider 获取登录提供商
func (c *BaseClient) GetProvider() LoginProvider {
	return c.Config.Provider
}

// 工具函数

// GenerateState 生成状态参数
func GenerateState() string {
	return fmt.Sprintf("state_%d", time.Now().UnixNano())
}

// BuildAuthURL 构建授权URL
func BuildAuthURL(baseURL string, params map[string]string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return baseURL
	}
	
	q := u.Query()
	for k, v := range params {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()
	
	return u.String()
}

// ParseCallback 解析回调参数
func ParseCallback(callbackURL string) (map[string]string, error) {
	u, err := url.Parse(callbackURL)
	if err != nil {
		return nil, err
	}
	
	params := make(map[string]string)
	for k, v := range u.Query() {
		if len(v) > 0 {
			params[k] = v[0]
		}
	}
	
	return params, nil
}

// JoinScopes 连接权限范围
func JoinScopes(scopes []LoginScope, separator string) string {
	if len(scopes) == 0 {
		return ""
	}
	
	scopeStrs := make([]string, len(scopes))
	for i, scope := range scopes {
		scopeStrs[i] = string(scope)
	}
	
	result := scopeStrs[0]
	for i := 1; i < len(scopeStrs); i++ {
		result += separator + scopeStrs[i]
	}
	
	return result
}

// ParseGender 解析性别
func ParseGender(gender string) Gender {
	switch gender {
	case "1", "male", "m", "男":
		return GenderMale
	case "2", "female", "f", "女":
		return GenderFemale
	default:
		return GenderUnknown
	}
}

// FormatUserInfo 格式化用户信息
func FormatUserInfo(userInfo *UserInfo) string {
	data, _ := json.MarshalIndent(userInfo, "", "  ")
	return string(data)
}

// IsValidProvider 验证登录提供商
func IsValidProvider(provider LoginProvider) bool {
	validProviders := []LoginProvider{
		WeChat, QQ, Weibo, Alipay, Baidu, Douyin, Taobao,
		Google, Facebook, GitHub, Twitter, LinkedIn, Microsoft, Apple, Discord,
	}
	
	for _, p := range validProviders {
		if p == provider {
			return true
		}
	}
	return false
}

// GetProviderName 获取提供商中文名称
func GetProviderName(provider LoginProvider) string {
	names := map[LoginProvider]string{
		WeChat:    "微信",
		QQ:        "QQ",
		Weibo:     "微博",
		Alipay:    "支付宝",
		Baidu:     "百度",
		Douyin:    "抖音",
		Taobao:    "淘宝",
		Google:    "Google",
		Facebook:  "Facebook",
		GitHub:    "GitHub",
		Twitter:   "Twitter",
		LinkedIn:  "LinkedIn",
		Microsoft: "Microsoft",
		Apple:     "Apple",
		Discord:   "Discord",
	}
	return names[provider]
}

// GetProviderIcon 获取提供商图标
func GetProviderIcon(provider LoginProvider) string {
	icons := map[LoginProvider]string{
		WeChat:    "🟢",
		QQ:        "🐧",
		Weibo:     "🔴",
		Alipay:    "💙",
		Baidu:     "🔵",
		Douyin:    "🎵",
		Taobao:    "🟠",
		Google:    "🔴",
		Facebook:  "🔵",
		GitHub:    "⚫",
		Twitter:   "🔵",
		LinkedIn:  "🔵",
		Microsoft: "🔵",
		Apple:     "⚫",
		Discord:   "🟣",
	}
	return icons[provider]
}

// ValidateConfig 验证配置
func ValidateConfig(config *LoginConfig) error {
	if config == nil {
		return fmt.Errorf("配置不能为空")
	}
	
	if !IsValidProvider(config.Provider) {
		return fmt.Errorf("不支持的登录提供商: %s", config.Provider)
	}
	
	if config.AppID == "" && config.ClientID == "" {
		return fmt.Errorf("AppID或ClientID不能为空")
	}
	
	if config.AppSecret == "" && config.ClientSecret == "" {
		return fmt.Errorf("AppSecret或ClientSecret不能为空")
	}
	
	if config.RedirectURI == "" {
		return fmt.Errorf("RedirectURI不能为空")
	}
	
	return nil
}

// MergeUserInfo 合并用户信息
func MergeUserInfo(base, update *UserInfo) *UserInfo {
	if base == nil {
		return update
	}
	if update == nil {
		return base
	}
	
	result := *base
	
	if update.Nickname != "" {
		result.Nickname = update.Nickname
	}
	if update.RealName != "" {
		result.RealName = update.RealName
	}
	if update.Avatar != "" {
		result.Avatar = update.Avatar
	}
	if update.Gender != GenderUnknown {
		result.Gender = update.Gender
	}
	if update.Email != "" {
		result.Email = update.Email
	}
	if update.Phone != "" {
		result.Phone = update.Phone
	}
	if update.Birthday != nil {
		result.Birthday = update.Birthday
	}
	if update.Bio != "" {
		result.Bio = update.Bio
	}
	if update.Website != "" {
		result.Website = update.Website
	}
	if update.Company != "" {
		result.Company = update.Company
	}
	
	return &result
}