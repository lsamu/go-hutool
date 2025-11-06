package threeloginutil

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

// WeChatClient 微信登录客户端
type WeChatClient struct {
	*BaseClient
}

// WeChatConfig 微信登录配置
type WeChatConfig struct {
	AppID       string   `json:"app_id"`       // 应用ID
	AppSecret   string   `json:"app_secret"`   // 应用密钥
	RedirectURI string   `json:"redirect_uri"` // 重定向URI
	Scopes      []LoginScope `json:"scopes"`   // 权限范围
}

// WeChatTokenResponse 微信令牌响应
type WeChatTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	OpenID       string `json:"openid"`
	Scope        string `json:"scope"`
	UnionID      string `json:"unionid"`
	ErrCode      int    `json:"errcode"`
	ErrMsg       string `json:"errmsg"`
}

// WeChatUserInfo 微信用户信息
type WeChatUserInfo struct {
	OpenID     string   `json:"openid"`
	UnionID    string   `json:"unionid"`
	Nickname   string   `json:"nickname"`
	Sex        int      `json:"sex"`
	Province   string   `json:"province"`
	City       string   `json:"city"`
	Country    string   `json:"country"`
	HeadImgURL string   `json:"headimgurl"`
	Privilege  []string `json:"privilege"`
	Language   string   `json:"language"`
	ErrCode    int      `json:"errcode"`
	ErrMsg     string   `json:"errmsg"`
}

// NewWeChatClient 创建微信登录客户端
func NewWeChatClient(config *WeChatConfig) *WeChatClient {
	baseConfig := &LoginConfig{
		Provider:    WeChat,
		AppID:       config.AppID,
		AppSecret:   config.AppSecret,
		RedirectURI: config.RedirectURI,
		Scopes:      config.Scopes,
	}
	
	return &WeChatClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// GetAuthURL 获取授权URL
func (c *WeChatClient) GetAuthURL(req *LoginRequest) (*LoginResponse, error) {
	if req.State == "" {
		req.State = GenerateState()
	}
	
	scopes := req.Scopes
	if len(scopes) == 0 {
		scopes = []LoginScope{ScopeBasic}
	}
	
	params := map[string]string{
		"appid":         c.Config.AppID,
		"redirect_uri":  url.QueryEscape(req.RedirectURI),
		"response_type": "code",
		"scope":         c.mapScopes(scopes),
		"state":         req.State,
	}
	
	authURL := BuildAuthURL("https://open.weixin.qq.com/connect/qrconnect", params) + "#wechat_redirect"
	
	return &LoginResponse{
		Success: true,
		AuthURL: authURL,
		State:   req.State,
	}, nil
}

// GetAccessToken 获取访问令牌
func (c *WeChatClient) GetAccessToken(req *TokenRequest) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("appid", c.Config.AppID)
	params.Set("secret", c.Config.AppSecret)
	params.Set("code", req.Code)
	params.Set("grant_type", "authorization_code")
	
	apiURL := "https://api.weixin.qq.com/sns/oauth2/access_token?" + params.Encode()
	
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var wechatResp WeChatTokenResponse
	if err := json.Unmarshal(body, &wechatResp); err != nil {
		return nil, err
	}
	
	if wechatResp.ErrCode != 0 {
		return &TokenResponse{
			Success:   false,
			Error:     strconv.Itoa(wechatResp.ErrCode),
			ErrorDesc: wechatResp.ErrMsg,
		}, nil
	}
	
	return &TokenResponse{
		Success:      true,
		AccessToken:  wechatResp.AccessToken,
		RefreshToken: wechatResp.RefreshToken,
		ExpiresIn:    int64(wechatResp.ExpiresIn),
		TokenType:    "Bearer",
		Scope:        wechatResp.Scope,
		OpenID:       wechatResp.OpenID,
		UnionID:      wechatResp.UnionID,
	}, nil
}

// RefreshToken 刷新令牌
func (c *WeChatClient) RefreshToken(refreshToken string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("appid", c.Config.AppID)
	params.Set("grant_type", "refresh_token")
	params.Set("refresh_token", refreshToken)
	
	apiURL := "https://api.weixin.qq.com/sns/oauth2/refresh_token?" + params.Encode()
	
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var wechatResp WeChatTokenResponse
	if err := json.Unmarshal(body, &wechatResp); err != nil {
		return nil, err
	}
	
	if wechatResp.ErrCode != 0 {
		return &TokenResponse{
			Success:   false,
			Error:     strconv.Itoa(wechatResp.ErrCode),
			ErrorDesc: wechatResp.ErrMsg,
		}, nil
	}
	
	return &TokenResponse{
		Success:      true,
		AccessToken:  wechatResp.AccessToken,
		RefreshToken: wechatResp.RefreshToken,
		ExpiresIn:    int64(wechatResp.ExpiresIn),
		TokenType:    "Bearer",
		Scope:        wechatResp.Scope,
		OpenID:       wechatResp.OpenID,
		UnionID:      wechatResp.UnionID,
	}, nil
}

// GetUserInfo 获取用户信息
func (c *WeChatClient) GetUserInfo(accessToken, openID string) (*UserInfo, error) {
	params := url.Values{}
	params.Set("access_token", accessToken)
	params.Set("openid", openID)
	params.Set("lang", "zh_CN")
	
	apiURL := "https://api.weixin.qq.com/sns/userinfo?" + params.Encode()
	
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var wechatUser WeChatUserInfo
	if err := json.Unmarshal(body, &wechatUser); err != nil {
		return nil, err
	}
	
	if wechatUser.ErrCode != 0 {
		return nil, fmt.Errorf("微信API错误: %s", wechatUser.ErrMsg)
	}
	
	// 转换为标准用户信息
	userInfo := &UserInfo{
		Provider: WeChat,
		OpenID:   wechatUser.OpenID,
		UnionID:  wechatUser.UnionID,
		Nickname: wechatUser.Nickname,
		Avatar:   wechatUser.HeadImgURL,
		Gender:   ParseGender(strconv.Itoa(wechatUser.Sex)),
		Country:  wechatUser.Country,
		Province: wechatUser.Province,
		City:     wechatUser.City,
		Language: wechatUser.Language,
		RawData:  make(map[string]interface{}),
	}
	
	// 保存原始数据
	rawData := make(map[string]interface{})
	json.Unmarshal(body, &rawData)
	userInfo.RawData = rawData
	
	return userInfo, nil
}

// mapScopes 映射权限范围
func (c *WeChatClient) mapScopes(scopes []LoginScope) string {
	if len(scopes) == 0 {
		return "snsapi_login"
	}
	
	// 如果包含profile权限，使用userinfo
	for _, scope := range scopes {
		if scope == ScopeProfile {
			return "snsapi_userinfo"
		}
	}
	
	// 默认使用login权限
	return "snsapi_login"
}