package threeloginutil

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// QQClient QQ登录客户端
type QQClient struct {
	*BaseClient
}

// QQConfig QQ登录配置
type QQConfig struct {
	AppID       string       `json:"app_id"`       // 应用ID
	AppKey      string       `json:"app_key"`      // 应用密钥
	RedirectURI string       `json:"redirect_uri"` // 重定向URI
	Scopes      []LoginScope `json:"scopes"`       // 权限范围
}

// QQTokenResponse QQ令牌响应
type QQTokenResponse struct {
	AccessToken  string `json:"access_token"`
	ExpiresIn    string `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Error        string `json:"error"`
	ErrorDesc    string `json:"error_description"`
}

// QQOpenIDResponse QQ OpenID响应
type QQOpenIDResponse struct {
	ClientID string `json:"client_id"`
	OpenID   string `json:"openid"`
}

// QQUserInfo QQ用户信息
type QQUserInfo struct {
	Ret             int    `json:"ret"`
	Msg             string `json:"msg"`
	Nickname        string `json:"nickname"`
	FigureURL       string `json:"figureurl"`
	FigureURL1      string `json:"figureurl_1"`
	FigureURL2      string `json:"figureurl_2"`
	FigureURLQQ1    string `json:"figureurl_qq_1"`
	FigureURLQQ2    string `json:"figureurl_qq_2"`
	Gender          string `json:"gender"`
	IsLost          int    `json:"is_lost"`
	VIP             string `json:"vip"`
	Level           string `json:"level"`
	Year            string `json:"year"`
	City            string `json:"city"`
	Province        string `json:"province"`
	Country         string `json:"country"`
}

// NewQQClient 创建QQ登录客户端
func NewQQClient(config *QQConfig) *QQClient {
	baseConfig := &LoginConfig{
		Provider:    QQ,
		AppID:       config.AppID,
		AppSecret:   config.AppKey,
		RedirectURI: config.RedirectURI,
		Scopes:      config.Scopes,
	}
	
	return &QQClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// GetAuthURL 获取授权URL
func (c *QQClient) GetAuthURL(req *LoginRequest) (*LoginResponse, error) {
	if req.State == "" {
		req.State = GenerateState()
	}
	
	scopes := req.Scopes
	if len(scopes) == 0 {
		scopes = []LoginScope{ScopeBasic}
	}
	
	params := map[string]string{
		"client_id":     c.Config.AppID,
		"redirect_uri":  url.QueryEscape(req.RedirectURI),
		"response_type": "code",
		"scope":         c.mapScopes(scopes),
		"state":         req.State,
	}
	
	authURL := BuildAuthURL("https://graph.qq.com/oauth2.0/authorize", params)
	
	return &LoginResponse{
		Success: true,
		AuthURL: authURL,
		State:   req.State,
	}, nil
}

// GetAccessToken 获取访问令牌
func (c *QQClient) GetAccessToken(req *TokenRequest) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("client_id", c.Config.AppID)
	params.Set("client_secret", c.Config.AppSecret)
	params.Set("code", req.Code)
	params.Set("redirect_uri", req.RedirectURI)
	params.Set("grant_type", "authorization_code")
	
	apiURL := "https://graph.qq.com/oauth2.0/token"
	
	resp, err := http.PostForm(apiURL, params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	bodyStr := string(body)
	
	// QQ返回的可能是URL编码格式或JSON格式
	if strings.Contains(bodyStr, "access_token=") {
		// URL编码格式
		values, err := url.ParseQuery(bodyStr)
		if err != nil {
			return nil, err
		}
		
		if errorCode := values.Get("error"); errorCode != "" {
			return &TokenResponse{
				Success:   false,
				Error:     errorCode,
				ErrorDesc: values.Get("error_description"),
			}, nil
		}
		
		expiresIn, _ := strconv.ParseInt(values.Get("expires_in"), 10, 64)
		
		return &TokenResponse{
			Success:      true,
			AccessToken:  values.Get("access_token"),
			RefreshToken: values.Get("refresh_token"),
			ExpiresIn:    expiresIn,
			TokenType:    "Bearer",
		}, nil
	} else {
		// JSON格式
		var qqResp QQTokenResponse
		if err := json.Unmarshal(body, &qqResp); err != nil {
			return nil, err
		}
		
		if qqResp.Error != "" {
			return &TokenResponse{
				Success:   false,
				Error:     qqResp.Error,
				ErrorDesc: qqResp.ErrorDesc,
			}, nil
		}
		
		expiresIn, _ := strconv.ParseInt(qqResp.ExpiresIn, 10, 64)
		
		return &TokenResponse{
			Success:      true,
			AccessToken:  qqResp.AccessToken,
			RefreshToken: qqResp.RefreshToken,
			ExpiresIn:    expiresIn,
			TokenType:    "Bearer",
		}, nil
	}
}

// RefreshToken 刷新令牌
func (c *QQClient) RefreshToken(refreshToken string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("client_id", c.Config.AppID)
	params.Set("client_secret", c.Config.AppSecret)
	params.Set("refresh_token", refreshToken)
	params.Set("grant_type", "refresh_token")
	
	apiURL := "https://graph.qq.com/oauth2.0/token"
	
	resp, err := http.PostForm(apiURL, params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	bodyStr := string(body)
	values, err := url.ParseQuery(bodyStr)
	if err != nil {
		return nil, err
	}
	
	if errorCode := values.Get("error"); errorCode != "" {
		return &TokenResponse{
			Success:   false,
			Error:     errorCode,
			ErrorDesc: values.Get("error_description"),
		}, nil
	}
	
	expiresIn, _ := strconv.ParseInt(values.Get("expires_in"), 10, 64)
	
	return &TokenResponse{
		Success:      true,
		AccessToken:  values.Get("access_token"),
		RefreshToken: values.Get("refresh_token"),
		ExpiresIn:    expiresIn,
		TokenType:    "Bearer",
	}, nil
}

// GetUserInfo 获取用户信息
func (c *QQClient) GetUserInfo(accessToken, openID string) (*UserInfo, error) {
	// 如果没有提供openID，先获取openID
	if openID == "" {
		var err error
		openID, err = c.getOpenID(accessToken)
		if err != nil {
			return nil, err
		}
	}
	
	params := url.Values{}
	params.Set("access_token", accessToken)
	params.Set("oauth_consumer_key", c.Config.AppID)
	params.Set("openid", openID)
	
	apiURL := "https://graph.qq.com/user/get_user_info?" + params.Encode()
	
	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var qqUser QQUserInfo
	if err := json.Unmarshal(body, &qqUser); err != nil {
		return nil, err
	}
	
	if qqUser.Ret != 0 {
		return nil, fmt.Errorf("QQ API错误: %s", qqUser.Msg)
	}
	
	// 选择最高质量的头像
	avatar := qqUser.FigureURLQQ2
	if avatar == "" {
		avatar = qqUser.FigureURLQQ1
	}
	if avatar == "" {
		avatar = qqUser.FigureURL2
	}
	if avatar == "" {
		avatar = qqUser.FigureURL1
	}
	if avatar == "" {
		avatar = qqUser.FigureURL
	}
	
	// 转换为标准用户信息
	userInfo := &UserInfo{
		Provider: QQ,
		OpenID:   openID,
		Nickname: qqUser.Nickname,
		Avatar:   avatar,
		Gender:   ParseGender(qqUser.Gender),
		Country:  qqUser.Country,
		Province: qqUser.Province,
		City:     qqUser.City,
		RawData:  make(map[string]interface{}),
	}
	
	// 保存原始数据
	rawData := make(map[string]interface{})
	json.Unmarshal(body, &rawData)
	userInfo.RawData = rawData
	
	return userInfo, nil
}

// getOpenID 获取OpenID
func (c *QQClient) getOpenID(accessToken string) (string, error) {
	params := url.Values{}
	params.Set("access_token", accessToken)
	
	apiURL := "https://graph.qq.com/oauth2.0/me?" + params.Encode()
	
	resp, err := http.Get(apiURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	bodyStr := string(body)
	
	// QQ返回的是JSONP格式，需要提取JSON部分
	re := regexp.MustCompile(`callback\(\s*(\{.*\})\s*\);`)
	matches := re.FindStringSubmatch(bodyStr)
	if len(matches) < 2 {
		return "", fmt.Errorf("无法解析OpenID响应")
	}
	
	var openIDResp QQOpenIDResponse
	if err := json.Unmarshal([]byte(matches[1]), &openIDResp); err != nil {
		return "", err
	}
	
	return openIDResp.OpenID, nil
}

// mapScopes 映射权限范围
func (c *QQClient) mapScopes(scopes []LoginScope) string {
	// QQ登录权限范围映射
	scopeMap := map[LoginScope]string{
		ScopeBasic:   "get_user_info",
		ScopeProfile: "get_user_info",
		ScopeEmail:   "get_user_info",
	}
	
	if len(scopes) == 0 {
		return "get_user_info"
	}
	
	var mappedScopes []string
	for _, scope := range scopes {
		if mapped, exists := scopeMap[scope]; exists {
			mappedScopes = append(mappedScopes, mapped)
		}
	}
	
	if len(mappedScopes) == 0 {
		return "get_user_info"
	}
	
	// 去重
	uniqueScopes := make(map[string]bool)
	for _, scope := range mappedScopes {
		uniqueScopes[scope] = true
	}
	
	result := ""
	for scope := range uniqueScopes {
		if result == "" {
			result = scope
		} else {
			result += "," + scope
		}
	}
	
	return result
}