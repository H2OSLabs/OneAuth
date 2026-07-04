package wechat

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
)

// handlerDeps holds the dependencies the WeChat OAuth handlers need from OneAuth.
// Set once via RegisterRoutes; treated as immutable thereafter.
type handlerDeps struct {
	hydraAdminURL       string
	httpClient          *http.Client
	executeAdminRequest func(ctx context.Context, req *http.Request) (*http.Response, error)
	getProvider         func(id string) (clientID, clientSecret, redirectURL string, ok bool)
}

var deps handlerDeps

// handleWeChatAuth constructs the WeChat QR-code login URL and redirects the browser.
// Ported verbatim from internal/server/api.go handleWeChatAuth (M1).
func handleWeChatAuth(w http.ResponseWriter, r *http.Request) {
	clientID, _, redirectURL, ok := deps.getProvider("wechat")
	if !ok || clientID == "" {
		http.Error(w, "wechat not configured", http.StatusServiceUnavailable)
		return
	}
	loginChallenge := r.URL.Query().Get("login_challenge")
	if loginChallenge == "" {
		http.Error(w, "missing login_challenge", http.StatusBadRequest)
		return
	}

	// Use login_challenge as state (production note: consider adding a random nonce).
	redirect := url.QueryEscape(redirectURL)
	wxURL := fmt.Sprintf("https://open.weixin.qq.com/connect/qrconnect?appid=%s&redirect_uri=%s&response_type=code&scope=snsapi_login&state=%s#wechat_redirect",
		url.QueryEscape(clientID), redirect, url.QueryEscape(loginChallenge))
	http.Redirect(w, r, wxURL, http.StatusFound)
}

// handleWeChatCallback handles the WeChat OAuth callback: exchanges code for
// access_token+openid, fetches user info, then accepts the Hydra login challenge.
// Ported verbatim from internal/server/api.go handleWeChatCallback (M1).
func handleWeChatCallback(w http.ResponseWriter, r *http.Request) {
	clientID, clientSecret, _, ok := deps.getProvider("wechat")
	if !ok || clientID == "" {
		http.Error(w, "wechat not configured", http.StatusServiceUnavailable)
		return
	}
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state") // = login_challenge
	if code == "" || state == "" {
		http.Error(w, "missing code/state", http.StatusBadRequest)
		return
	}

	// 1) Exchange code for access_token.
	tokenURL := fmt.Sprintf("https://api.weixin.qq.com/sns/oauth2/access_token?appid=%s&secret=%s&code=%s&grant_type=authorization_code",
		url.QueryEscape(clientID), url.QueryEscape(clientSecret), url.QueryEscape(code))
	resp, err := deps.httpClient.Get(tokenURL)
	if err != nil {
		http.Error(w, "wechat token error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	var tokenResp struct {
		AccessToken string `json:"access_token"`
		OpenID      string `json:"openid"`
		UnionID     string `json:"unionid"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil || tokenResp.ErrCode != 0 || tokenResp.AccessToken == "" {
		log.Printf("WeChat token resp error: code=%d msg=%s", tokenResp.ErrCode, tokenResp.ErrMsg)
		http.Error(w, "wechat token invalid", http.StatusBadGateway)
		return
	}

	// 2) Fetch user info.
	userURL := fmt.Sprintf("https://api.weixin.qq.com/sns/userinfo?access_token=%s&openid=%s",
		url.QueryEscape(tokenResp.AccessToken), url.QueryEscape(tokenResp.OpenID))
	uresp, err := deps.httpClient.Get(userURL)
	if err != nil {
		http.Error(w, "wechat userinfo error", http.StatusBadGateway)
		return
	}
	defer uresp.Body.Close()
	var userInfo struct {
		OpenID   string `json:"openid"`
		UnionID  string `json:"unionid"`
		Nickname string `json:"nickname"`
		HeadImg  string `json:"headimgurl"`
	}
	_ = json.NewDecoder(uresp.Body).Decode(&userInfo)

	// 3) Accept Hydra login.
	unionOrOpen := userInfo.UnionID
	if unionOrOpen == "" {
		unionOrOpen = tokenResp.OpenID
	}
	admin := strings.TrimSuffix(deps.hydraAdminURL, "/")
	acceptURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/login/accept?login_challenge=%s", admin, url.QueryEscape(state))
	payload := map[string]interface{}{
		"subject":      fmt.Sprintf("wechat:%s", unionOrOpen),
		"remember":     true,
		"remember_for": 3600,
		"context": map[string]interface{}{
			"wechat_nickname": userInfo.Nickname,
			"wechat_avatar":   userInfo.HeadImg,
		},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPut, acceptURL, bytes.NewReader(body))
	if err != nil {
		http.Error(w, "hydra accept error", http.StatusBadGateway)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	aresp, err := deps.executeAdminRequest(r.Context(), req)
	if err != nil {
		log.Printf("Hydra login accept error: %v", err)
		http.Error(w, "hydra accept error", http.StatusBadGateway)
		return
	}
	defer aresp.Body.Close()
	if aresp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(aresp.Body)
		log.Printf("Hydra login accept failed: %s", string(b))
		http.Error(w, "hydra login accept failed", http.StatusBadGateway)
		return
	}
	var data struct {
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(aresp.Body).Decode(&data); err != nil || data.RedirectTo == "" {
		http.Error(w, "hydra decode failed", http.StatusBadGateway)
		return
	}
	http.Redirect(w, r, data.RedirectTo, http.StatusFound)
}
