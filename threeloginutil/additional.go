package threeloginutil

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// WeiboClient 微博登录客户端
type WeiboClient struct {
	*BaseClient
	client *http.Client
}

// NewWeiboClient 创建微博登录客户端
func NewWeiboClient(config *LoginConfig) *WeiboClient {
	return &WeiboClient{
		BaseClient: NewBaseClient(config),
		client:     &http.Client{},
	}
}

// GetAuthURL 获取授权URL
func (w *WeiboClient) GetAuthURL(req *LoginRequest) (*LoginResponse, error) {
	params := url.Values{}
	params.Set("client_id", w.Config.ClientID)
	params.Set("redirect_uri", w.Config.RedirectURI)
	params.Set("response_type", "code")
	if len(req.Scopes) > 0 {
		params.Set("scope", JoinScopes(req.Scopes, ","))
	}
	params.Set("state", req.State)
	
	authURL := fmt.Sprintf("https://api.weibo.com/oauth2/authorize?%s", params.Encode())
	
	return &LoginResponse{
		Success: true,
		AuthURL: authURL,
		State:   req.State,
	}, nil
}

// GetAccessToken 获取访问令牌
func (w *WeiboClient) GetAccessToken(req *TokenRequest) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("client_id", w.Config.ClientID)
	data.Set("client_secret", w.Config.ClientSecret)
	data.Set("grant_type", "authorization_code")
	data.Set("code", req.Code)
	data.Set("redirect_uri", w.Config.RedirectURI)
	
	resp, err := w.client.PostForm("https://api.weibo.com/oauth2/access_token", data)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	if errorMsg, exists := result["error"]; exists {
		return &TokenResponse{
			Success: false,
			Error:   fmt.Sprintf("%v", errorMsg),
		}, nil
	}
	
	token := &TokenResponse{
		Success:     true,
		AccessToken: fmt.Sprintf("%v", result["access_token"]),
		TokenType:   "Bearer",
	}
	
	if expiresIn, ok := result["expires_in"].(float64); ok {
		token.ExpiresIn = int64(expiresIn)
	}
	
	if uid, ok := result["uid"].(string); ok {
		token.OpenID = uid
	}
	
	return token, nil
}

// RefreshToken 刷新令牌
func (w *WeiboClient) RefreshToken(refreshToken string) (*TokenResponse, error) {
	return &TokenResponse{
		Success: false,
		Error:   "weibo does not support refresh token",
	}, nil
}

// GetUserInfo 获取用户信息
func (w *WeiboClient) GetUserInfo(accessToken, openID string) (*UserInfo, error) {
	// 获取用户详细信息
	userURL := fmt.Sprintf("https://api.weibo.com/2/users/show.json?access_token=%s&uid=%s", accessToken, openID)
	
	resp, err := w.client.Get(userURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	if errorCode, exists := result["error_code"]; exists {
		return nil, fmt.Errorf("weibo error: %v - %v", errorCode, result["error"])
	}
	
	userInfo := &UserInfo{
		Provider: Weibo,
		OpenID:   openID,
		Nickname: getStringFromResult(result, "screen_name"),
		Avatar:   getStringFromResult(result, "profile_image_url"),
		Gender:   parseWeiboGender(getStringFromResult(result, "gender")),
		Location: getStringFromResult(result, "location"),
	}
	
	// 微博特有字段
	userInfo.Extra = make(map[string]string)
	if verified, ok := result["verified"].(bool); ok && verified {
		userInfo.Extra["verified"] = "true"
		userInfo.Extra["verified_reason"] = getStringFromResult(result, "verified_reason")
	}
	
	return userInfo, nil
}

// FacebookClient Facebook登录客户端
type FacebookClient struct {
	*BaseClient
	client *http.Client
}

// NewFacebookClient 创建Facebook登录客户端
func NewFacebookClient(config *LoginConfig) *FacebookClient {
	return &FacebookClient{
		BaseClient: NewBaseClient(config),
		client:     &http.Client{},
	}
}

// GetAuthURL 获取授权URL
func (f *FacebookClient) GetAuthURL(req *LoginRequest) (*LoginResponse, error) {
	params := url.Values{}
	params.Set("client_id", f.Config.ClientID)
	params.Set("redirect_uri", f.Config.RedirectURI)
	params.Set("response_type", "code")
	if len(req.Scopes) > 0 {
		params.Set("scope", JoinScopes(req.Scopes, ","))
	}
	params.Set("state", req.State)
	
	authURL := fmt.Sprintf("https://www.facebook.com/v18.0/dialog/oauth?%s", params.Encode())
	
	return &LoginResponse{
		Success: true,
		AuthURL: authURL,
		State:   req.State,
	}, nil
}

// GetAccessToken 获取访问令牌
func (f *FacebookClient) GetAccessToken(req *TokenRequest) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("client_id", f.Config.ClientID)
	params.Set("client_secret", f.Config.ClientSecret)
	params.Set("code", req.Code)
	params.Set("redirect_uri", f.Config.RedirectURI)
	
	tokenURL := fmt.Sprintf("https://graph.facebook.com/v18.0/oauth/access_token?%s", params.Encode())
	
	resp, err := f.client.Get(tokenURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	if errorMsg, exists := result["error"]; exists {
		return &TokenResponse{
			Success: false,
			Error:   fmt.Sprintf("%v", errorMsg),
		}, nil
	}
	
	token := &TokenResponse{
		Success:     true,
		AccessToken: fmt.Sprintf("%v", result["access_token"]),
		TokenType:   "Bearer",
	}
	
	if expiresIn, ok := result["expires_in"].(float64); ok {
		token.ExpiresIn = int64(expiresIn)
	}
	
	return token, nil
}

// RefreshToken 刷新令牌
func (f *FacebookClient) RefreshToken(refreshToken string) (*TokenResponse, error) {
	params := url.Values{}
	params.Set("grant_type", "fb_exchange_token")
	params.Set("client_id", f.Config.ClientID)
	params.Set("client_secret", f.Config.ClientSecret)
	params.Set("fb_exchange_token", refreshToken)
	
	tokenURL := fmt.Sprintf("https://graph.facebook.com/v18.0/oauth/access_token?%s", params.Encode())
	
	resp, err := f.client.Get(tokenURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	if errorMsg, exists := result["error"]; exists {
		return &TokenResponse{
			Success: false,
			Error:   fmt.Sprintf("%v", errorMsg),
		}, nil
	}
	
	token := &TokenResponse{
		Success:     true,
		AccessToken: fmt.Sprintf("%v", result["access_token"]),
		TokenType:   "Bearer",
	}
	
	if expiresIn, ok := result["expires_in"].(float64); ok {
		token.ExpiresIn = int64(expiresIn)
	}
	
	return token, nil
}

// GetUserInfo 获取用户信息
func (f *FacebookClient) GetUserInfo(accessToken, openID string) (*UserInfo, error) {
	fields := "id,name,email,picture,gender,locale,timezone,verified"
	userURL := fmt.Sprintf("https://graph.facebook.com/v18.0/me?fields=%s&access_token=%s", fields, accessToken)
	
	resp, err := f.client.Get(userURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	if errorMsg, exists := result["error"]; exists {
		return nil, fmt.Errorf("facebook error: %v", errorMsg)
	}
	
	userInfo := &UserInfo{
		Provider: Facebook,
		OpenID:   getStringFromResult(result, "id"),
		Nickname: getStringFromResult(result, "name"),
		Email:    getStringFromResult(result, "email"),
		Gender:   ParseGender(getStringFromResult(result, "gender")),
	}
	
	// 处理头像
	if picture, ok := result["picture"].(map[string]interface{}); ok {
		if data, ok := picture["data"].(map[string]interface{}); ok {
			userInfo.Avatar = getStringFromResult(data, "url")
		}
	}
	
	// Facebook特有字段
	userInfo.Extra = map[string]string{
		"locale": getStringFromResult(result, "locale"),
	}
	
	if verified, ok := result["verified"].(bool); ok {
		userInfo.Extra["verified"] = fmt.Sprintf("%v", verified)
	}
	
	if timezone, ok := result["timezone"].(float64); ok {
		userInfo.Extra["timezone"] = fmt.Sprintf("%.0f", timezone)
	}
	
	return userInfo, nil
}

// 辅助函数

// getStringFromResult 从结果中获取字符串值
func getStringFromResult(result map[string]interface{}, key string) string {
	if val, ok := result[key]; ok {
		return fmt.Sprintf("%v", val)
	}
	return ""
}

// parseWeiboGender 解析微博性别
func parseWeiboGender(gender string) Gender {
	switch gender {
	case "m":
		return GenderMale
	case "f":
		return GenderFemale
	default:
		return GenderUnknown
	}
}