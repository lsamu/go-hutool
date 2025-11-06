package threeloginutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// GitHubClient GitHub登录客户端
type GitHubClient struct {
	*BaseClient
}

// GitHubConfig GitHub登录配置
type GitHubConfig struct {
	ClientID     string       `json:"client_id"`     // 客户端ID
	ClientSecret string       `json:"client_secret"` // 客户端密钥
	RedirectURI  string       `json:"redirect_uri"`  // 重定向URI
	Scopes       []LoginScope `json:"scopes"`        // 权限范围
}

// GitHubTokenResponse GitHub令牌响应
type GitHubTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
	ErrorDesc   string `json:"error_description"`
}

// GitHubUserInfo GitHub用户信息
type GitHubUserInfo struct {
	ID              int64     `json:"id"`
	Login           string    `json:"login"`
	NodeID          string    `json:"node_id"`
	AvatarURL       string    `json:"avatar_url"`
	GravatarID      string    `json:"gravatar_id"`
	URL             string    `json:"url"`
	HTMLURL         string    `json:"html_url"`
	FollowersURL    string    `json:"followers_url"`
	FollowingURL    string    `json:"following_url"`
	GistsURL        string    `json:"gists_url"`
	StarredURL      string    `json:"starred_url"`
	SubscriptionsURL string   `json:"subscriptions_url"`
	OrganizationsURL string   `json:"organizations_url"`
	ReposURL        string    `json:"repos_url"`
	EventsURL       string    `json:"events_url"`
	ReceivedEventsURL string  `json:"received_events_url"`
	Type            string    `json:"type"`
	SiteAdmin       bool      `json:"site_admin"`
	Name            string    `json:"name"`
	Company         string    `json:"company"`
	Blog            string    `json:"blog"`
	Location        string    `json:"location"`
	Email           string    `json:"email"`
	Hireable        bool      `json:"hireable"`
	Bio             string    `json:"bio"`
	TwitterUsername string    `json:"twitter_username"`
	PublicRepos     int       `json:"public_repos"`
	PublicGists     int       `json:"public_gists"`
	Followers       int       `json:"followers"`
	Following       int       `json:"following"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// NewGitHubClient 创建GitHub登录客户端
func NewGitHubClient(config *GitHubConfig) *GitHubClient {
	baseConfig := &LoginConfig{
		Provider:     GitHub,
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		RedirectURI:  config.RedirectURI,
		Scopes:       config.Scopes,
	}
	
	return &GitHubClient{
		BaseClient: NewBaseClient(baseConfig),
	}
}

// GetAuthURL 获取授权URL
func (c *GitHubClient) GetAuthURL(req *LoginRequest) (*LoginResponse, error) {
	if req.State == "" {
		req.State = GenerateState()
	}
	
	scopes := req.Scopes
	if len(scopes) == 0 {
		scopes = []LoginScope{ScopeBasic}
	}
	
	params := map[string]string{
		"client_id":     c.Config.ClientID,
		"redirect_uri":  req.RedirectURI,
		"scope":         c.mapScopes(scopes),
		"state":         req.State,
		"allow_signup":  "true",
	}
	
	authURL := BuildAuthURL("https://github.com/login/oauth/authorize", params)
	
	return &LoginResponse{
		Success: true,
		AuthURL: authURL,
		State:   req.State,
	}, nil
}

// GetAccessToken 获取访问令牌
func (c *GitHubClient) GetAccessToken(req *TokenRequest) (*TokenResponse, error) {
	data := map[string]string{
		"client_id":     c.Config.ClientID,
		"client_secret": c.Config.ClientSecret,
		"code":          req.Code,
		"redirect_uri":  req.RedirectURI,
	}
	
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	
	httpReq, err := http.NewRequest("POST", "https://github.com/login/oauth/access_token", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	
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
	
	var githubResp GitHubTokenResponse
	if err := json.Unmarshal(body, &githubResp); err != nil {
		return nil, err
	}
	
	if githubResp.Error != "" {
		return &TokenResponse{
			Success:   false,
			Error:     githubResp.Error,
			ErrorDesc: githubResp.ErrorDesc,
		}, nil
	}
	
	return &TokenResponse{
		Success:     true,
		AccessToken: githubResp.AccessToken,
		TokenType:   githubResp.TokenType,
		Scope:       githubResp.Scope,
	}, nil
}

// RefreshToken 刷新令牌（GitHub不支持刷新令牌）
func (c *GitHubClient) RefreshToken(refreshToken string) (*TokenResponse, error) {
	return nil, fmt.Errorf("GitHub不支持刷新令牌")
}

// GetUserInfo 获取用户信息
func (c *GitHubClient) GetUserInfo(accessToken, openID string) (*UserInfo, error) {
	httpReq, err := http.NewRequest("GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	
	httpReq.Header.Set("Authorization", "token "+accessToken)
	httpReq.Header.Set("Accept", "application/vnd.github.v3+json")
	
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API错误: %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	var githubUser GitHubUserInfo
	if err := json.Unmarshal(body, &githubUser); err != nil {
		return nil, err
	}
	
	// 转换为标准用户信息
	userInfo := &UserInfo{
		Provider:       GitHub,
		OpenID:         strconv.FormatInt(githubUser.ID, 10),
		Nickname:       githubUser.Login,
		RealName:       githubUser.Name,
		Avatar:         githubUser.AvatarURL,
		Email:          githubUser.Email,
		Location:       githubUser.Location,
		Bio:            githubUser.Bio,
		Website:        githubUser.Blog,
		Company:        githubUser.Company,
		Verified:       githubUser.SiteAdmin,
		FollowersCount: githubUser.Followers,
		FollowingCount: githubUser.Following,
		CreatedAt:      &githubUser.CreatedAt,
		UpdatedAt:      &githubUser.UpdatedAt,
		RawData:        make(map[string]interface{}),
	}
	
	// 保存原始数据
	rawData := make(map[string]interface{})
	json.Unmarshal(body, &rawData)
	userInfo.RawData = rawData
	
	// 如果需要邮箱信息且当前邮箱为空，尝试获取邮箱
	if userInfo.Email == "" {
		if email, err := c.getUserEmail(accessToken); err == nil {
			userInfo.Email = email
		}
	}
	
	return userInfo, nil
}

// getUserEmail 获取用户邮箱
func (c *GitHubClient) getUserEmail(accessToken string) (string, error) {
	httpReq, err := http.NewRequest("GET", "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", err
	}
	
	httpReq.Header.Set("Authorization", "token "+accessToken)
	httpReq.Header.Set("Accept", "application/vnd.github.v3+json")
	
	client := &http.Client{}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("获取邮箱失败: %d", resp.StatusCode)
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	
	if err := json.Unmarshal(body, &emails); err != nil {
		return "", err
	}
	
	// 查找主邮箱
	for _, email := range emails {
		if email.Primary && email.Verified {
			return email.Email, nil
		}
	}
	
	// 如果没有主邮箱，返回第一个已验证的邮箱
	for _, email := range emails {
		if email.Verified {
			return email.Email, nil
		}
	}
	
	return "", fmt.Errorf("未找到可用邮箱")
}

// mapScopes 映射权限范围
func (c *GitHubClient) mapScopes(scopes []LoginScope) string {
	// GitHub权限范围映射
	scopeMap := map[LoginScope]string{
		ScopeBasic:    "user:email",
		ScopeProfile:  "user",
		ScopeEmail:    "user:email",
		ScopeWrite:    "repo",
	}
	
	if len(scopes) == 0 {
		return "user:email"
	}
	
	var mappedScopes []string
	for _, scope := range scopes {
		if mapped, exists := scopeMap[scope]; exists {
			mappedScopes = append(mappedScopes, mapped)
		}
	}
	
	if len(mappedScopes) == 0 {
		return "user:email"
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