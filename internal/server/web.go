package server

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"path"
	"strings"
	"time"

	"one-auth/internal/config"
	"one-auth/internal/lockout"
)

// webServerOptions holds optional dependencies for testing.
type webServerOptions struct {
	lockoutManager *lockout.Manager
}

// WebServerOption configures optional WebServer behavior.
type WebServerOption func(*webServerOptions)

// WithLockoutManager injects a custom lockout manager (for testing).
func WithLockoutManager(m *lockout.Manager) WebServerOption {
	return func(o *webServerOptions) {
		o.lockoutManager = m
	}
}

// NewWebServer 创建 Web 服务器（静态文件服务 + API 代理）
func NewWebServer(cfg *config.Config, distFS fs.FS, opts ...WebServerOption) *http.Server {
	var wsOpts webServerOptions
	for _, o := range opts {
		o(&wsOpts)
	}

	if distFS == nil {
		log.Printf("⚠️  Warning: No web files provided, using empty filesystem")
		distFS = emptyFS{}
	}

	// 创建 HTTP 多路复用器
	mux := http.NewServeMux()

	// 1. 代理 SMS API 到 API 服务器
	apiURL, err := url.Parse(cfg.APIProxyURL)
	if err != nil {
		log.Printf("⚠️  Warning: Invalid API_PROXY_URL '%s': %v", cfg.APIProxyURL, err)
		apiURL, _ = url.Parse("http://localhost:8080")
	}
	apiProxy := httputil.NewSingleHostReverseProxy(apiURL)
	mux.Handle("/api/", apiProxy)
	mux.Handle("/admin/api/", apiProxy) // Admin API 也代理到 API 服务器

	// 2. 代理 Kratos API
	kratosURL, err := url.Parse(cfg.KratosProxyURL)
	if err != nil {
		log.Printf("⚠️  Warning: Invalid KRATOS_PROXY_URL '%s': %v", cfg.KratosProxyURL, err)
		kratosURL, _ = url.Parse("http://localhost:4433")
	}
	kratosProxy := httputil.NewSingleHostReverseProxy(kratosURL)

	// 修改请求以保持 Host 和 Cookie 一致性
	// Kratos 根据请求的 Host 生成 ui.action 等 URL，必须传入公网 Host
	originalDirector := kratosProxy.Director
	kratosProxy.Director = func(req *http.Request) {
		// 保存原始 Host（浏览器访问的公网域名）
		origHost := req.Host
		origProto := req.Header.Get("X-Forwarded-Proto")
		if origProto == "" {
			if req.TLS != nil {
				origProto = "https"
			} else {
				origProto = "http"
			}
		}

		originalDirector(req)

		// originalDirector 会把 Host 改为 kratos:4433，恢复为公网域名
		// 这样 Kratos 生成的 URL（ui.action 等）会用公网地址
		req.Host = origHost
		req.Header.Set("X-Forwarded-Host", origHost)
		req.Header.Set("X-Forwarded-Proto", origProto)
		req.Header.Set("X-Forwarded-For", req.RemoteAddr)
	}

	// Account lockout: wrap login proxy to track failures
	lockoutMgr := wsOpts.lockoutManager
	if lockoutMgr == nil {
		lockoutMgr = lockout.NewManager(
			cfg.AccountLockoutThreshold,
			cfg.AccountLockoutDuration,
		)
	}

	mux.HandleFunc("/self-service/", func(w http.ResponseWriter, r *http.Request) {
		// Only intercept login POST submissions
		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/login") {
			handleLoginWithLockout(w, r, kratosProxy, lockoutMgr)
			return
		}
		kratosProxy.ServeHTTP(w, r)
	})
	mux.Handle("/sessions/", kratosProxy)

	if cfg.AccountLockoutThreshold > 0 {
		log.Printf("🔒 Account lockout enabled: %d failures → locked for %s",
			cfg.AccountLockoutThreshold, cfg.AccountLockoutDuration)
	}

	// 3. 处理静态文件（SPA 路由）
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		serveSPA(w, r, distFS)
	})

	log.Println("🌐 Web server configured:")
	log.Printf("   - Static files: SPA routing")
	log.Printf("   - /api/* → %s", apiURL.String())
	log.Printf("   - /admin/api/* → %s", apiURL.String())
	log.Printf("   - /self-service/* → %s", kratosURL.String())
	log.Printf("   - /sessions/* → %s", kratosURL.String())

	return &http.Server{
		Addr:         cfg.WebAddr,
		Handler:      enableWebCORS(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}

// enableWebCORS 为 Web 服务器添加 CORS 支持
func enableWebCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}

		// 设置 CORS 头
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Cookie, X-Session-Token, X-Requested-With, Accept")
		w.Header().Set("Access-Control-Expose-Headers", "Content-Type, Set-Cookie")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		// 处理 OPTIONS 预检请求
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// serveSPA 提供 SPA 应用服务
func serveSPA(w http.ResponseWriter, r *http.Request, distFS fs.FS) {
	// 清理路径
	urlPath := r.URL.Path
	if urlPath == "/" {
		urlPath = "/index.html"
	}

	// 去掉开头的 /
	filePath := strings.TrimPrefix(urlPath, "/")

	// 尝试读取文件
	file, err := distFS.Open(filePath)
	if err != nil {
		// 文件不存在，返回 index.html（用于 SPA 路由）
		file, err = distFS.Open("index.html")
		if err != nil {
			// index.html 也不存在
			http.Error(w, "Web UI not available", http.StatusNotFound)
			return
		}
		filePath = "index.html"
	}
	defer file.Close()

	// 获取文件信息
	stat, err := file.Stat()
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	// 如果是目录，尝试读取 index.html
	if stat.IsDir() {
		indexPath := path.Join(filePath, "index.html")
		file.Close()
		file, err = distFS.Open(indexPath)
		if err != nil {
			// 返回根 index.html
			file, err = distFS.Open("index.html")
			if err != nil {
				http.Error(w, "Web UI not available", http.StatusNotFound)
				return
			}
		}
		defer file.Close()
		stat, _ = file.Stat()
	}

	// 设置 Content-Type
	contentType := getContentType(filePath)
	w.Header().Set("Content-Type", contentType)

	// 提供文件内容
	http.ServeContent(w, r, stat.Name(), stat.ModTime(), file.(io.ReadSeeker))
}

// getContentType 根据文件扩展名获取 Content-Type
func getContentType(filename string) string {
	ext := strings.ToLower(path.Ext(filename))
	switch ext {
	case ".html":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "application/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	case ".ico":
		return "image/x-icon"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	case ".ttf":
		return "font/ttf"
	case ".eot":
		return "application/vnd.ms-fontobject"
	default:
		return "application/octet-stream"
	}
}

// handleLoginWithLockout wraps the Kratos login proxy with account lockout checks.
func handleLoginWithLockout(w http.ResponseWriter, r *http.Request, proxy *httputil.ReverseProxy, mgr *lockout.Manager) {
	// Read body to extract identifier
	body, err := io.ReadAll(r.Body)
	if err != nil {
		proxy.ServeHTTP(w, r)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	// Try to extract identifier from JSON or form data
	identifier := ""
	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") {
		var loginReq struct {
			Identifier string `json:"identifier"`
		}
		if json.Unmarshal(body, &loginReq) == nil {
			identifier = loginReq.Identifier
		}
	} else {
		// Parse form data
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ParseForm()
		identifier = r.FormValue("identifier")
		// Restore body for proxy
		r.Body = io.NopCloser(bytes.NewReader(body))
	}

	if identifier == "" {
		// Can't determine user, just proxy through
		proxy.ServeHTTP(w, r)
		return
	}

	// Check lockout
	if locked, lockedUntil := mgr.IsLocked(identifier); locked {
		remaining := int(time.Until(lockedUntil).Seconds())
		if remaining < 1 {
			remaining = 1
		}
		log.Printf("[Lockout] Blocked login attempt for locked account: %s (locked for %ds more)", identifier, remaining)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":   "account_locked",
			"message": "Account is temporarily locked due to too many failed login attempts",
			"locked_until":      lockedUntil.Format(time.RFC3339),
			"remaining_seconds": remaining,
		})
		return
	}

	// Proxy to Kratos and capture response status
	recorder := &responseRecorder{ResponseWriter: w, statusCode: 200}
	proxy.ServeHTTP(recorder, r)

	// Track result: Kratos returns 400 for login failures, 200 for success
	if recorder.statusCode == http.StatusBadRequest || recorder.statusCode == http.StatusUnauthorized {
		if mgr.RecordFailure(identifier) {
			log.Printf("[Lockout] Account locked after failed login: %s", identifier)
		}
	} else if recorder.statusCode == http.StatusOK || recorder.statusCode == http.StatusFound {
		mgr.RecordSuccess(identifier)
	}
}

// responseRecorder wraps http.ResponseWriter to capture the status code.
type responseRecorder struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

func (r *responseRecorder) WriteHeader(code int) {
	if !r.written {
		r.statusCode = code
		r.written = true
	}
	r.ResponseWriter.WriteHeader(code)
}

// emptyFS 空文件系统（当嵌入失败时使用）
type emptyFS struct{}

func (emptyFS) Open(name string) (fs.File, error) {
	return nil, fs.ErrNotExist
}
