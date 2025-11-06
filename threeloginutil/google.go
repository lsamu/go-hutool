package threeloginutil

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// GoogleClient Google登录客户端
type GoogleClient struct {
	*BaseClient
}

// GoogleConfig Google登录配置
type GoogleConfig struct {
	ClientID     string       `json:"client_id"`     // 客户端ID
	ClientSecret string       `json:"client_secret"` // 客户端密钥
	RedirectURI  string       `json:"redirect_uri"`  // 重定向URI
	Scopes       []LoginScope `json:"scopes"`        // 权限范围
}

// GoogleTokenResponse Google令牌响应
type GoogleTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
	IDToken      string `json:"id_token"`
	Error        string `json:"error"`
	ErrorDesc    string `json:"error_description"`
}

// GoogleUserInfo Google用户信息
type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Locale        string `json:"locale"`
	HD            string `json:"hd"`
}

// NewGoogleClient 创建Google登录客户端
func NewGoogleClient(config *GoogleConfig) *GoogleClient {
	baseConfig := &LoginConfig{
		Provider:     Google,
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		RedirectURI:  config.RedirectURI,
		Scopes:       config.Scopes,
	}
	
	return &GoogleClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// GetAuthURL 获取授权URL
func (c *GoogleClient) GetAuthURL(req *LoginRequest) (*LoginResponse, error) {
	if req.State == "" {
		req.State = GenerateState()
	}
	
	scopes := req.Scopes
	if len(scopes) == 0 {
		scopes = []LoginScope{ScopeBasic, ScopeProfile, ScopeEmail}
	}
	
	params := map[string]string{
		"client_id":     c.Config.ClientID,
		"redirect_uri":  req.RedirectURI,
		"response_type": "code",
		"scope":         c.mapScopes(scopes),
		"state":         req.State,
		"access_type":   "offline",
		"prompt":        "consent",
	}
	
	authURL := BuildAuthURL("https://accounts.google.com/o/oauth2/v2/auth", params)
	
	return &LoginResponse{
		Success: true,
		AuthURL: authURL,
		State:   req.State,
	}, nil
}

// GetAccessToken 获取访问令牌
func (c *GoogleClient) GetAccessToken(req *TokenRequest) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("client_id", c.Config.ClientID)
	data.Set("client_secret", c.Config.ClientSecret)
	data.Set("code", req.Code)
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", req.RedirectURI)
	
	httpReq, err := http.NewRequest("POST", "https://oauth2.googleapis.com/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var googleResp GoogleTokenResponse
	if err := json.Unmarshal(body, &googleResp); err != nil {
		return nil, err
	}
	
	if googleResp.Error != "" {
		return &TokenResponse{
			Success:   false,
			Error:     googleResp.Error,
			ErrorDesc: googleResp.ErrorDesc,
		}, nil
	}
	
	return &TokenResponse{
		Success:      true,
		AccessToken:  googleResp.AccessToken,
		RefreshToken: googleResp.RefreshToken,
		ExpiresIn:    int64(googleResp.ExpiresIn),
		TokenType:    googleResp.TokenType,
		Scope:        googleResp.Scope,
		Extra: map[string]string{
			"id_token": googleResp.IDToken,
		},
	}, nil
}

// RefreshToken 刷新令牌
func (c *GoogleClient) RefreshToken(refreshToken string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("client_id", c.Config.ClientID)
	data.Set("client_secret", c.Config.ClientSecret)
	data.Set("refresh_token", refreshToken)
	data.Set("grant_type", "refresh_token")
	
	httpReq, err := http.NewRequest("POST", "https://oauth2.googleapis.com/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var googleResp GoogleTokenResponse
	if err := json.Unmarshal(body, &googleResp); err != nil {
		return nil, err
	}
	
	if googleResp.Error != "" {
		return &TokenResponse{
			Success:   false,
			Error:     googleResp.Error,
			ErrorDesc: googleResp.ErrorDesc,
		}, nil
	}
	
	return &TokenResponse{
		Success:     true,
		AccessToken: googleResp.AccessToken,
		ExpiresIn:   int64(googleResp.ExpiresIn),
		TokenType:   googleResp.TokenType,
		Scope:       googleResp.Scope,
	}, nil
}

// GetUserInfo 获取用户信息
func (c *GoogleClient) GetUserInfo(accessToken, openID string) (*UserInfo, error) {
	httpReq, err := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return nil, err
	}
	
	httpReq.Header.Set("Authorization", "Bearer "+accessToken)
	
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Google API错误: %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var googleUser GoogleUserInfo
	if err := json.Unmarshal(body, &googleUser); err != nil {
		return nil, err
	}
	
	// 转换为标准用户信息
	userInfo := &UserInfo{
		Provider: Google,
		OpenID:   googleUser.ID,
		Nickname: googleUser.Name,
		RealName: googleUser.Name,
		Avatar:   googleUser.Picture,
		Email:    googleUser.Email,
		Language: googleUser.Locale,
		Verified: googleUser.VerifiedEmail,
		RawData:  make(map[string]interface{}),
	}
	
	// 保存原始数据
	rawData := make(map[string]interface{})
	json.Unmarshal(body, &rawData)
	userInfo.RawData = rawData
	
	return userInfo, nil
}

// mapScopes 映射权限范围
func (c *GoogleClient) mapScopes(scopes []LoginScope) string {
	// Google权限范围映射
	scopeMap := map[LoginScope]string{
		ScopeBasic:   "openid",
		ScopeProfile: "profile",
		ScopeEmail:   "email",
	}
	
	if len(scopes) == 0 {
		return "openid profile email"
	}
	
	var mappedScopes []string
	for _, scope := range scopes {
		if mapped, exists := scopeMap[scope]; exists {
			mappedScopes = append(mappedScopes, mapped)
		}
	}
	
	if len(mappedScopes) == 0 {
		return "openid profile email"
	}
	
	// 去重
	uniqueScopes := make(map[string]bool)
	for _, scope := range mappedScopes {
		uniqueScopes[scope] = true
	}
	
	var result []string
	for scope := range uniqueScopes {
		result = append(result, scope)
	}
	
	return strings.Join(result, " ")
}