package server

import (
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"
)

// OAuth2ProxyHandler OAuth2/Hydra 反向代理
// 将前端的 /api/oauth2/* 请求代理到 Hydra Public API
func (s *APIServer) OAuth2ProxyHandler() http.Handler {
	hydraURL, err := url.Parse(s.config.HydraPublicURL)
	if err != nil {
		log.Fatalf("Invalid Hydra Public URL: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(hydraURL)

	// 自定义 Director（请求修改）
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		// 重写路径：/api/oauth2/* -> /oauth2/*
		req.URL.Path = strings.TrimPrefix(req.URL.Path, "/api")

		// 记录代理请求
		log.Printf("🔄 [OAuth2 Proxy] %s %s -> %s", req.Method, req.URL.Path, hydraURL.String()+req.URL.Path)

		// 添加追踪 Header
		req.Header.Set("X-Forwarded-By", "OneAuth")

		// Debug: Log cookies to diagnose CSRF issues
		if cookie := req.Header.Get("Cookie"); cookie != "" {
			log.Printf("🍪 [OAuth2 Proxy] Cookies forwarded: %s", cookie)
		} else {
			log.Printf("⚠️ [OAuth2 Proxy] No cookies in request!")
		}
	}

	// 自定义错误处理
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("❌ [OAuth2 Proxy] Error: %v, URL: %s", err, r.URL.String())
		http.Error(w, "OAuth2 服务暂时不可用", http.StatusBadGateway)
	}

	// 响应日志
	proxy.ModifyResponse = func(resp *http.Response) error {
		log.Printf("✅ [OAuth2 Proxy] Response: %d %s", resp.StatusCode, resp.Request.URL.Path)
		return nil
	}

	return proxy
}

// KratosProxyHandler Kratos 反向代理
// 将前端的 /api/kratos/* 请求代理到 Kratos Public API
func (s *APIServer) KratosProxyHandler() http.Handler {
	kratosURL, err := url.Parse(s.config.KratosPublicURL)
	if err != nil {
		log.Fatalf("Invalid Kratos Public URL: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(kratosURL)

	// 自定义 Transport，增加超时时间
	// 密码修改等操作可能需要较长时间（密码哈希计算）
	proxy.Transport = &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
	}

	// 自定义 Director
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		// 重写路径：/api/kratos/* -> /*
		req.URL.Path = strings.TrimPrefix(req.URL.Path, "/api/kratos")
		if req.URL.Path == "" {
			req.URL.Path = "/"
		}

		// 记录代理请求
		log.Printf("🔄 [Kratos Proxy] %s %s -> %s", req.Method, req.URL.Path, kratosURL.String()+req.URL.Path)

		// 确保 Cookie 正确传递
		req.Header.Set("X-Forwarded-By", "OneAuth")
	}

	// 错误处理
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("❌ [Kratos Proxy] Error: %v, URL: %s", err, r.URL.String())
		http.Error(w, "认证服务暂时不可用", http.StatusBadGateway)
	}

	// 响应处理
	proxy.ModifyResponse = func(resp *http.Response) error {
		log.Printf("✅ [Kratos Proxy] Response: %d %s", resp.StatusCode, resp.Request.URL.Path)

		// 可以在这里增强响应数据
		// 例如：添加自定义字段、记录监控指标等

		return nil
	}

	return proxy
}

// WellKnownProxyHandler OIDC Discovery 代理
// 将 /.well-known/* 请求代理到 Hydra
func (s *APIServer) WellKnownProxyHandler() http.Handler {
	hydraURL, err := url.Parse(s.config.HydraPublicURL)
	if err != nil {
		log.Fatalf("Invalid Hydra Public URL: %v", err)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 只代理 openid-configuration
		if !strings.HasSuffix(r.URL.Path, "/openid-configuration") &&
			!strings.HasSuffix(r.URL.Path, "/jwks.json") {
			http.NotFound(w, r)
			return
		}

		// 构建目标 URL
		targetURL := hydraURL.String() + r.URL.Path
		if r.URL.RawQuery != "" {
			targetURL += "?" + r.URL.RawQuery
		}

		log.Printf("🔄 [OIDC Discovery] %s -> %s", r.URL.Path, targetURL)

		// 创建代理请求
		proxyReq, err := http.NewRequestWithContext(r.Context(), r.Method, targetURL, r.Body)
		if err != nil {
			log.Printf("❌ [OIDC Discovery] Failed to create request: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// 复制 Headers
		for k, vv := range r.Header {
			for _, v := range vv {
				proxyReq.Header.Add(k, v)
			}
		}

		// 发送请求
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(proxyReq)
		if err != nil {
			log.Printf("❌ [OIDC Discovery] Request failed: %v", err)
			http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
			return
		}
		defer resp.Body.Close()

		// 读取响应
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			log.Printf("❌ [OIDC Discovery] Failed to read response: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// 如果是 openid-configuration，需要修改端点 URL
		if strings.HasSuffix(r.URL.Path, "/openid-configuration") {
			body = s.rewriteOIDCDiscovery(body, r)
		}

		// 复制响应 Headers
		for k, vv := range resp.Header {
			for _, v := range vv {
				w.Header().Add(k, v)
			}
		}

		w.WriteHeader(resp.StatusCode)
		w.Write(body)

		log.Printf("✅ [OIDC Discovery] Response: %d", resp.StatusCode)
	})
}

// HydraDirectProxyHandler 直通代理到 Hydra Public API（不重写路径）
// 用于 /oauth2/*, /userinfo 等标准 OAuth2/OIDC 端点
// 由 Traefik 统一入口路由到此，客户端不直接访问 Hydra
func (s *APIServer) HydraDirectProxyHandler() http.Handler {
	hydraURL, err := url.Parse(s.config.HydraPublicURL)
	if err != nil {
		log.Fatalf("Invalid Hydra Public URL: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(hydraURL)

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.Header.Set("X-Forwarded-By", "OneAuth")
		log.Printf("🔄 [Hydra Direct] %s %s → %s%s", req.Method, req.URL.Path, hydraURL.String(), req.URL.Path)
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("❌ [Hydra Direct] Error: %v, URL: %s", err, r.URL.String())
		http.Error(w, "OAuth2 服务暂时不可用", http.StatusBadGateway)
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		log.Printf("✅ [Hydra Direct] Response: %d %s", resp.StatusCode, resp.Request.URL.Path)
		// 删除 Hydra 自带的 CORS 头，避免与 enableCORS 中间件产生重复响应头
		resp.Header.Del("Access-Control-Allow-Origin")
		resp.Header.Del("Access-Control-Allow-Methods")
		resp.Header.Del("Access-Control-Allow-Headers")
		resp.Header.Del("Access-Control-Allow-Credentials")
		resp.Header.Del("Access-Control-Expose-Headers")
		resp.Header.Del("Access-Control-Max-Age")
		return nil
	}

	return proxy
}

// KratosDirectProxyHandler 直通代理到 Kratos Public API（不重写路径）
// 用于 /self-service/*, /sessions/* 等 Kratos 标准端点
// 由 Traefik 统一入口路由到此，客户端不直接访问 Kratos
func (s *APIServer) KratosDirectProxyHandler() http.Handler {
	kratosURL, err := url.Parse(s.config.KratosPublicURL)
	if err != nil {
		log.Fatalf("Invalid Kratos Public URL: %v", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(kratosURL)

	// 使用与 KratosProxyHandler 一致的超时配置（密码哈希计算耗时较长）
	proxy.Transport = &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
	}

	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		// 透传 Traefik 注入的 X-Forwarded-* 头（Kratos 用这些头生成正确的 Cookie 和重定向 URL）
		if req.Header.Get("X-Forwarded-Host") == "" {
			req.Header.Set("X-Forwarded-Host", req.Host)
		}
		if req.Header.Get("X-Forwarded-Proto") == "" {
			req.Header.Set("X-Forwarded-Proto", "https")
		}
		req.Header.Set("X-Forwarded-By", "OneAuth")
		log.Printf("🔄 [Kratos Direct] %s %s → %s%s", req.Method, req.URL.Path, kratosURL.String(), req.URL.Path)
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("❌ [Kratos Direct] Error: %v, URL: %s", err, r.URL.String())
		http.Error(w, "认证服务暂时不可用", http.StatusBadGateway)
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		log.Printf("✅ [Kratos Direct] Response: %d %s", resp.StatusCode, resp.Request.URL.Path)
		// 删除 Kratos 自带的 CORS 头，避免与 enableCORS 中间件产生重复响应头
		resp.Header.Del("Access-Control-Allow-Origin")
		resp.Header.Del("Access-Control-Allow-Methods")
		resp.Header.Del("Access-Control-Allow-Headers")
		resp.Header.Del("Access-Control-Allow-Credentials")
		resp.Header.Del("Access-Control-Expose-Headers")
		resp.Header.Del("Access-Control-Max-Age")
		return nil
	}

	return proxy
}

// rewriteOIDCDiscovery 重写 OIDC Discovery 文档中的端点 URL
// 将 Hydra 的内部 URL 替换为 OneAuth 的公开 URL
func (s *APIServer) rewriteOIDCDiscovery(body []byte, r *http.Request) []byte {
	// 获取当前请求的 scheme 和 host
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	host := r.Host

	baseURL := scheme + "://" + host

	// 简单的字符串替换
	// 将 Hydra 的 URL 替换为 OneAuth 的 URL
	replaced := strings.ReplaceAll(string(body), s.config.HydraPublicURL, baseURL+"/api")

	log.Printf("🔧 [OIDC Discovery] Rewritten URLs: %s -> %s/api", s.config.HydraPublicURL, baseURL)

	return []byte(replaced)
}
