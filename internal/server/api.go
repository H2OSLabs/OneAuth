package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"one-auth/internal/audit"
	"one-auth/internal/config"
	"one-auth/internal/db"
	"one-auth/internal/kratos"
	"one-auth/internal/lockout"
	"one-auth/internal/oidc/crypto"
	"one-auth/internal/oidc/providers"
	"one-auth/internal/oidc/registry"
	"one-auth/internal/oidc/renderer"
	"one-auth/internal/ratelimit"
	"one-auth/internal/rbac"
	"one-auth/internal/sms"

	// Register custom OIDC adapters (wechat) via init().
	_ "one-auth/internal/oidc/adapters/wechat"
)

const hydraRedirectMaxHops = 8

// APIServer API 服务器（SMS + 扩展功能）
type APIServer struct {
	config           *config.Config
	smsHandler       *sms.Handler
	kratosClient     *kratos.Client
	httpClient       *http.Client
	noRedirectClient *http.Client
	hydraAdminAuth   hydraAdminAuthorizer
	miniTokenMu      sync.Mutex
	miniAccessToken  string
	miniTokenExpiry  time.Time
	uiConfig         map[string]config.ClientUIConfig
	dbPool           *db.Pool
	auditLogger      *audit.Logger
	rateLimiter      *ratelimit.Middleware
	roleRegistry     *rbac.RoleRegistry
	lockoutManager   *lockout.Manager
	providerRepo     *providers.Repo
	providerKEK      *crypto.KEK
	providerRenderer renderer.ConfigRenderer
}

type hydraAdminAuthorizer interface {
	AuthorizationHeader(ctx context.Context) (string, error)
}

// NewAPIServer 创建 API 服务器
// lockoutMgr is optional — pass nil to disable lockout admin endpoints.
func NewAPIServer(cfg *config.Config, lockoutMgr *lockout.Manager) *http.Server {
	// 初始化 SMS 提供商
	var smsProvider sms.Provider
	var err error

	if cfg.SMS.Provider == "aliyun" {
		aliyunCfg := &sms.AliyunConfig{
			AccessKeyID:     cfg.SMS.Aliyun.AccessKeyID,
			AccessKeySecret: cfg.SMS.Aliyun.AccessKeySecret,
			SignName:        cfg.SMS.Aliyun.SignName,
			TemplateCode:    cfg.SMS.Aliyun.TemplateCode,
			Endpoint:        cfg.SMS.Aliyun.Endpoint,
		}
		smsProvider, err = sms.NewAliyunSMS(aliyunCfg)
		if err != nil {
			log.Printf("⚠️  Warning: Failed to initialize SMS provider: %v", err)
		}
	}

	// 创建 SMS Sender
	var smsSender *sms.Sender
	if smsProvider != nil {
		smsSender = sms.NewSender(smsProvider, &sms.Config{
			Provider:         cfg.SMS.Provider,
			CodeLength:       cfg.SMS.CodeLength,
			CodeExpiration:   cfg.SMS.CodeExpiration,
			RateLimitPerHour: cfg.SMS.RateLimitPerHour,
		})
	}

	// 创建 API 服务器实例
	apiServer := &APIServer{
		config:       cfg,
		smsHandler:   sms.NewHandler(smsSender),
		kratosClient: kratos.NewClient(cfg.KratosAdminURL, cfg.KratosPublicURL),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		noRedirectClient: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}

	// 加载 UI 配置
	uiConfig, err := config.LoadClientUIConfig("")
	if err != nil {
		log.Printf("⚠️  Warning: Failed to load UI config: %v", err)
		apiServer.uiConfig = make(map[string]config.ClientUIConfig)
	} else {
		apiServer.uiConfig = uiConfig
	}

	if token := strings.TrimSpace(cfg.HydraAdminToken); token != "" {
		if !strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = "Bearer " + token
		}
		apiServer.hydraAdminAuth = &staticHydraAdminAuthorizer{header: token}
	} else if cfg.HydraAdminClientID != "" && cfg.HydraAdminClientSecret != "" {
		apiServer.hydraAdminAuth = newHydraClientCredentialsAuthorizer(cfg, apiServer.httpClient)
	} else {
		log.Println("⚠️  Hydra admin token/client credentials not configured; admin API requests will be unauthenticated")
	}

	// 初始化数据库（可选，用于审计日志等）
	if cfg.DatabaseDSN != "" {
		pool, err := db.New(cfg.DatabaseDSN)
		if err != nil {
			log.Printf("⚠️  Warning: Failed to connect to database: %v (audit logging disabled)", err)
		} else {
			if err := pool.Migrate(); err != nil {
				log.Printf("⚠️  Warning: Database migration failed: %v (audit logging disabled)", err)
				pool.Close()
			} else {
				apiServer.dbPool = pool
				apiServer.auditLogger = audit.NewLogger(pool.DB)
				log.Println("✅ Database connected, audit logging enabled")
			}
		}
	} else {
		log.Println("ℹ️  ONEAUTH_DSN not set, audit logging disabled")
	}

	if apiServer.auditLogger == nil {
		apiServer.auditLogger = audit.NewLogger(nil) // no-op logger
	}

	// 初始化 Rate Limiting
	rlCfg, err := ratelimit.LoadConfig("config/ratelimit.json")
	if err != nil {
		log.Printf("⚠️  Warning: Failed to load rate limit config: %v (using defaults)", err)
		rlCfg = ratelimit.DefaultConfig()
	}
	apiServer.rateLimiter = ratelimit.NewMiddleware(rlCfg)
	log.Printf("✅ Rate limiting enabled (%d rules)", len(rlCfg.Rules))

	// 初始化 RBAC
	roleReg, err := rbac.NewRoleRegistry("config/roles.json")
	if err != nil {
		log.Printf("⚠️  Warning: Failed to load roles config: %v (RBAC disabled, superadmin-only mode)", err)
	} else {
		apiServer.roleRegistry = roleReg
		log.Printf("✅ RBAC loaded (%d roles)", len(roleReg.ListRoles()))
	}

	// Store lockout manager (shared with web server)
	apiServer.lockoutManager = lockoutMgr

	// 初始化 OIDC provider 动态配置（可选，需要 KEK + DB）
	if cfg.ProviderKEK != "" && apiServer.dbPool != nil {
		// Diagnostic: print length + first/last 4 chars of KEK so misconfigurations
		// (wrong source winning, truncation, etc.) are easy to spot. Never log full secret.
		k := cfg.ProviderKEK
		head, tail := "", ""
		if len(k) >= 4 {
			head = k[:4]
			tail = k[len(k)-4:]
		} else {
			head = k
		}
		log.Printf("🔑 KEK loaded from env: len=%d, head=%q, tail=%q", len(k), head, tail)
		kek, err := crypto.NewKEK(cfg.ProviderKEK)
		if err != nil {
			log.Fatalf("❌ ONEAUTH_PROVIDER_KEK invalid: %v", err)
		}
		apiServer.providerKEK = kek
		apiServer.providerRepo = providers.NewRepo(apiServer.dbPool.DB)
		apiServer.providerRenderer = renderer.NewKratosRenderer(renderer.KratosRendererConfig{
			TemplatePath: cfg.KratosTemplatePath,
			OutputPath:   cfg.KratosConfigPath,
			Repo:         apiServer.providerRepo,
			KEK:          apiServer.providerKEK,
		})
		if err := providers.SeedIfEmpty(context.Background(), apiServer.providerRepo, apiServer.providerKEK, cfg.KratosConfigPath); err != nil {
			log.Printf("⚠️  oidc bootstrap seed failed: %v", err)
		}
		// One-time migration: M1 stored client_secret in a dedicated BYTEA column.
		// M2 stores it inside config_json with ENC: prefix. Idempotent — safe to
		// re-run on every startup.
		if migrated, err := apiServer.providerRepo.LegacySecretMigration(
			context.Background(),
			func(ct []byte) ([]byte, error) { return apiServer.providerKEK.Decrypt(ct) },
			func(plain string) (string, error) { return apiServer.providerKEK.EncryptString(plain) },
		); err != nil {
			log.Printf("⚠️  oidc legacy secret migration failed: %v", err)
		} else if migrated > 0 {
			log.Printf("✅ migrated %d legacy client_secret_encrypted into config_json", migrated)
		}
		if err := apiServer.providerRenderer.Render(context.Background()); err != nil {
			log.Printf("⚠️  oidc initial render failed: %v", err)
		}
		log.Println("✅ OIDC provider dynamic configuration enabled")
	} else {
		log.Println("ℹ️  OIDC provider dynamic configuration disabled (no KEK or DB)")
	}

	// 启动配置文件热更新
	configWatcher := config.NewFileWatcher(5 * time.Second)
	configWatcher.Watch("config/ratelimit.json", func() {
		newCfg, err := ratelimit.LoadConfig("config/ratelimit.json")
		if err != nil {
			log.Printf("[ConfigWatcher] Failed to reload ratelimit.json: %v", err)
			return
		}
		apiServer.rateLimiter.UpdateConfig(newCfg)
	})
	if apiServer.roleRegistry != nil {
		configWatcher.Watch("config/roles.json", func() {
			if err := apiServer.roleRegistry.Load("config/roles.json"); err != nil {
				log.Printf("[ConfigWatcher] Failed to reload roles.json: %v", err)
				return
			}
			log.Println("[ConfigWatcher] roles.json reloaded")
		})
	}
	configWatcher.Watch("config/ui-config.json", func() {
		newUI, err := config.LoadClientUIConfig("")
		if err != nil {
			log.Printf("[ConfigWatcher] Failed to reload ui-config.json: %v", err)
			return
		}
		apiServer.uiConfig = newUI
		log.Println("[ConfigWatcher] ui-config.json reloaded")
	})
	configWatcher.Start()

	// 创建 HTTP 多路复用器
	mux := http.NewServeMux()

	// 注册 API 端点
	if smsSender != nil {
		// Kratos Courier 集成端点 - Kratos 通过此接口发送 SMS
		mux.HandleFunc("/api/kratos/courier", apiServer.handleKratosCourier)
		log.Println("📱 Kratos Courier integration:")
		log.Println("   POST /api/kratos/courier (Kratos → OneAuth → Aliyun SMS)")
		log.Println("   ✅ SMS 验证码登录完全由 Kratos 原生 code 方法处理")

		// 安全的手机号密码恢复端点（内部封装 SMS API，不直接暴露）
		mux.HandleFunc("/api/recovery/phone/init", apiServer.handlePhoneRecoveryInit)
		mux.HandleFunc("/api/recovery/phone/verify", apiServer.handlePhoneRecoveryVerify)
		log.Println("🔐 Secure Phone Recovery endpoints:")
		log.Println("   POST /api/recovery/phone/init   -> 发起手机号密码恢复（内部调用 SMS）")
		log.Println("   POST /api/recovery/phone/verify -> 验证并重置密码（Kratos Admin API）")
	} else {
		log.Println("⚠️  SMS provider not configured")
	}

	// Hydra OAuth2 Web端登录流程 (统一登录页)
	// 注意: OneAuth Web (:80) 提供前端页面 /hydra/login
	// 这里的API端点 (:8080) 供前端页面调用
	mux.HandleFunc("/api/hydra/login/accept", apiServer.handleWebHydraLoginAccept)
	mux.HandleFunc("/api/hydra/consent/info", apiServer.handleWebHydraConsentInfo)
	mux.HandleFunc("/api/hydra/consent/accept", apiServer.handleWebHydraConsentAccept)
	mux.HandleFunc("/api/hydra/consent/reject", apiServer.handleHydraConsentReject)
	mux.HandleFunc("/api/hydra/logout/info", apiServer.handleWebHydraLogoutInfo)
	mux.HandleFunc("/api/hydra/logout/accept", apiServer.handleWebHydraLogoutAccept)
	log.Println("🔐 Hydra OAuth2 Web endpoints (API):")
	log.Println("   PUT  /api/hydra/login/accept   -> Web端接受登录Challenge")
	log.Println("   GET  /api/hydra/consent/info   -> 获取Consent请求详情(scope等)")
	log.Println("   PUT  /api/hydra/consent/accept -> Web端接受Consent")
	log.Println("   PUT  /api/hydra/consent/reject -> Web端拒绝Consent")
	log.Println("   GET  /api/hydra/logout/info    -> 获取Logout请求详情")
	log.Println("   PUT  /api/hydra/logout/accept  -> Web端接受Logout")

	// Hydra OIDC Broker: 微信登录桥接 (旧端点,保留兼容)
	mux.HandleFunc("/hydra/login", apiServer.handleHydraLogin)
	mux.HandleFunc("/hydra/login/accept", apiServer.handleHydraLoginAccept)
	mux.HandleFunc("/hydra/consent", apiServer.handleHydraConsent)
	mux.HandleFunc("/hydra/consent/accept", apiServer.handleHydraConsentAccept)
	log.Println("🔐 Hydra WeChat broker endpoints (Legacy):")
	log.Println("   GET  /hydra/login          -> 展示登录（含 WeChat 模拟按钮）")
	log.Println("   POST /hydra/login/accept   -> 接受登录并跳转回 Hydra")
	log.Println("   GET  /hydra/consent        -> 展示同意页面")
	log.Println("   POST /hydra/consent/accept -> 接受同意并跳转回 Hydra")

	// Register custom-adapter routes (currently just wechat: /wechat/auth + /wechat/callback).
	for _, tm := range registry.List().Custom {
		if tm.Adapter == nil {
			continue
		}
		tm.Adapter.RegisterRoutes(mux, registry.Deps{
			HydraAdminURL:  cfg.HydraAdminURL,
			HydraIssuerURL: cfg.HydraPublicURL,
			ExecuteAdminRequest: func(ctx context.Context, req *http.Request) (*http.Response, error) {
				return apiServer.executeHydraAdminRequest(ctx, req)
			},
			GetProvider: func(id string) (clientID, clientSecret, redirectURL string, ok bool) {
				if apiServer.providerRepo == nil {
					return "", "", "", false
				}
				p, err := apiServer.providerRepo.Get(context.Background(), id)
				if err != nil {
					return "", "", "", false
				}
				var m map[string]any
				if err := json.Unmarshal(p.ConfigJSON, &m); err != nil {
					return "", "", "", false
				}
				sec := ""
				if v, isStr := m["client_secret"].(string); isStr {
					if crypto.IsEncrypted(v) {
						if dec, derr := apiServer.providerKEK.DecryptString(v); derr == nil {
							sec = dec
						}
					} else {
						sec = v
					}
				}
				redirect := ""
				if v, isStr := m["redirect_url"].(string); isStr {
					redirect = v
				}
				return p.ClientID, sec, redirect, true
			},
		})
	}
	// Native OAuth helper endpoints
	mux.HandleFunc("/oauth/native/wechat", apiServer.handleNativeWeChat)
	mux.HandleFunc("/oauth/native/cli", apiServer.handleNativeCLI)
	mux.HandleFunc("/oauth/native/session", apiServer.handleNativeSession)
	mux.HandleFunc("/oauth/token/verify", apiServer.handleTokenVerify)
	log.Println("🟦 Native OAuth endpoints:")
	log.Println("   POST /oauth/native/wechat  -> 小程序代理授权码登录")
	log.Println("   POST /oauth/native/cli     -> CLI 工具密码登录")
	log.Println("   GET  /oauth/native/session -> 通过 Access Token 查询身份")
	log.Println("   POST /oauth/token/verify   -> 业务后端 Token 校验")

	// Web OAuth2 silent token exchange (Kratos session -> OAuth2 tokens)
	mux.HandleFunc("/api/oauth/web/exchange", apiServer.handleWebOAuthTokenExchange)
	log.Println("🔁 Web OAuth2 Token Exchange:")
	log.Println("   POST /api/oauth/web/exchange -> Web 端静默登录换取 OAuth2 Token")

	// 统一 OAuth2 Token 刷新服务 (供所有产品使用)
	mux.HandleFunc("/api/oauth/refresh", apiServer.handleOAuthRefresh)
	log.Println("🔄 Unified OAuth2 Token Refresh:")
	log.Println("   POST /api/oauth/refresh    -> 统一 Token 刷新服务 (All Products)")

	// 统一 OAuth2 登出服务 (供所有产品使用)
	mux.HandleFunc("/api/oauth/logout", apiServer.handleOAuthLogout)
	log.Println("🚪 Unified OAuth2 Logout:")
	log.Println("   POST /api/oauth/logout     -> 统一登出服务 (API 方式)")

	// 重定向式登出 - 撤销 Kratos session
	mux.HandleFunc("/api/auth/logout", apiServer.handleRedirectLogout)
	log.Println("   GET  /api/auth/logout      -> 撤销 Kratos session (重定向式)")

	mux.HandleFunc("/api/kratos/set-password", apiServer.handleSetPassword)

	// UI Customization Configuration Endpoint
	mux.HandleFunc("/api/public/ui-config", apiServer.handlePublicUIConfig)
	log.Println("🎨 UI Config Endpoint:")
	log.Println("   GET  /api/public/ui-config -> 获取客户端 UI 定制配置")

	// Theme CSS Files Endpoint
	mux.HandleFunc("/api/public/themes/", apiServer.handleThemeCSS)
	log.Println("🎨 Theme CSS Endpoint:")
	log.Println("   GET  /api/public/themes/{name}.css -> 获取主题 CSS 文件")

	// ========================================
	// 反向代理端点 (统一入口)
	// ========================================

	// OAuth2/Hydra 代理 - 将 /api/oauth2/* 代理到 Hydra Public API
	mux.Handle("/api/oauth2/", apiServer.OAuth2ProxyHandler())
	log.Println("🔄 OAuth2/Hydra Proxy:")
	log.Println("   /api/oauth2/*  -> Hydra Public API")
	log.Println("   ✅ 统一 OAuth2 入口，支持 OIDC Discovery")

	// Kratos 代理 - 将 /api/kratos/* 代理到 Kratos Public API
	// 注意: /api/kratos/courier 保留原有逻辑（SMS 发送）
	mux.HandleFunc("/api/kratos/", func(w http.ResponseWriter, r *http.Request) {
		// Courier 端点不代理，使用原有 SMS 逻辑
		if strings.HasPrefix(r.URL.Path, "/api/kratos/courier") ||
			strings.HasPrefix(r.URL.Path, "/api/kratos/set-password") {
			// 这些端点由原有 handler 处理（已在上面注册）
			http.NotFound(w, r)
			return
		}
		// 其他 Kratos 端点代理到 Kratos Public API
		apiServer.KratosProxyHandler().ServeHTTP(w, r)
	})
	log.Println("🔄 Kratos Proxy:")
	log.Println("   /api/kratos/self-service/*  -> Kratos Public API")
	log.Println("   /api/kratos/sessions/*      -> Kratos Public API")
	log.Println("   /api/kratos/courier         -> OneAuth SMS (不代理)")
	log.Println("   ✅ 统一认证入口，支持业务逻辑增强")

	// OIDC Discovery 代理 - 支持自动发现
	mux.Handle("/.well-known/", apiServer.WellKnownProxyHandler())
	log.Println("🔄 OIDC Discovery Proxy:")
	log.Println("   /.well-known/openid-configuration -> Hydra (with URL rewrite)")
	log.Println("   /.well-known/jwks.json -> Hydra")
	log.Println("   ✅ 客户端可通过 OIDC Discovery 自动获取端点")

	// OAuth2/OIDC 直通代理 - 统一走 OneAuth API，客户端不直接访问 Hydra/Kratos
	// Traefik 将 /oauth2/*, /userinfo, /self-service/*, /sessions/* 路由到此
	mux.Handle("/oauth2/", apiServer.HydraDirectProxyHandler())
	mux.Handle("/userinfo", apiServer.HydraDirectProxyHandler())
	mux.Handle("/self-service/", apiServer.KratosDirectProxyHandler())
	mux.Handle("/sessions/", apiServer.KratosDirectProxyHandler())
	log.Println("🔄 Unified Direct Proxy (统一入口，不直达 Hydra/Kratos):")
	log.Println("   /oauth2/*       -> Hydra Public API (direct, no path rewrite)")
	log.Println("   /userinfo       -> Hydra Public API (direct)")
	log.Println("   /self-service/* -> Kratos Public API (direct, no path rewrite)")
	log.Println("   /sessions/*     -> Kratos Public API (direct, no path rewrite)")

	// Admin Management API
	apiServer.registerAdminRoutes(mux)

	// 健康检查端点
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return &http.Server{
		Addr:         cfg.APIAddr,
		Handler:      apiServer.rateLimiter.Handler(enableCORS(mux)),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}

// handleKratosCourier 处理 Kratos Courier HTTP 请求
// Kratos 会调用这个端点来发送 SMS 验证码
func (s *APIServer) handleKratosCourier(w http.ResponseWriter, r *http.Request) {
	// 验证 API Key（支持 Authorization 和 X-API-Key 两种 header）
	apiKey := r.Header.Get("Authorization")
	if apiKey == "" {
		apiKey = r.Header.Get("X-API-Key")
	}
	expected := strings.TrimSpace(s.config.KratosCourierAPIKey)
	if expected == "" {
		// fallback to old hard-coded value for backward compatibility
		expected = "internal-kratos-courier-key"
	}
	if apiKey != expected {
		log.Printf("⚠️ Invalid API key from Kratos courier (got header Authorization=%q, X-API-Key=%q)",
			r.Header.Get("Authorization"), r.Header.Get("X-API-Key"))
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 读取请求体
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("❌ Failed to read request body: %v", err)
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Failed to read request",
		})
		return
	}

	var req struct {
		To           string `json:"to"`            // 接收者（手机号或邮箱）
		TemplateType string `json:"template_type"` // 模板类型（保留供未来使用）
		Code         string `json:"code"`          // 验证码
	}

	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		log.Printf("❌ Failed to decode request: %v", err)
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Invalid request format",
		})
		return
	}

	log.Printf("📬 Kratos courier: to=%s, template=%s, code=%s", req.To, req.TemplateType, req.Code)

	// 验证必填字段
	if req.To == "" || req.Code == "" {
		log.Printf("⚠️ Missing required fields: to=%s, code=%s", req.To, req.Code)
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Missing required fields",
		})
		return
	}

	// 判断是手机号还是邮箱
	if !strings.Contains(req.To, "@") {
		// 手机号 - 调用阿里云 SMS
		// 注意：purpose 参数目前固定为 "verification"，template_type 保留供未来使用
		err := s.smsHandler.SendSpecificCode(r.Context(), req.To, "verification", req.Code)
		if err != nil {
			log.Printf("❌ Failed to send SMS: %v", err)
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"success": false,
				"message": "Failed to send SMS",
			})
			return
		}

		log.Printf("✅ SMS sent to %s", req.To)
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"message": "SMS sent successfully",
		})
	} else {
		// 邮箱 - 由 Kratos SMTP 处理，这里直接返回成功
		log.Printf("ℹ️ Email delivery delegated to Kratos SMTP")
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"message": "Email handled by Kratos",
		})
	}
}

// handleSetPassword 处理注册后密码设置请求
func (s *APIServer) handleSetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"success": false,
			"message": "Method not allowed",
		})
		return
	}

	var req struct {
		IdentityID string `json:"identityId"`
		Password   string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "Invalid request payload",
		})
		return
	}

	password := strings.TrimSpace(req.Password)
	if password == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"message": "密码不能为空",
		})
		return
	}

	identityID, err := s.identityIDFromSession(r)
	if err != nil {
		log.Printf("❌ Failed to resolve identity from session: %v", err)
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
			"success": false,
			"message": "会话无效或已过期",
		})
		return
	}

	if identityID == "" {
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
			"success": false,
			"message": "未找到身份信息",
		})
		return
	}

	if req.IdentityID != "" && req.IdentityID != identityID {
		respondJSON(w, http.StatusForbidden, map[string]interface{}{
			"success": false,
			"message": "身份信息不匹配",
		})
		return
	}

	if err := s.kratosClient.SetIdentityPassword(r.Context(), identityID, password); err != nil {
		log.Printf("❌ Failed to set identity password: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"message": "设置密码失败，请稍后重试",
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "密码已更新",
	})
}

// identityIDFromSession 使用请求附带的 Kratos 会话获取身份 ID
func (s *APIServer) identityIDFromSession(r *http.Request) (string, error) {
	baseURL := strings.TrimSuffix(s.config.KratosPublicURL, "/")
	if baseURL == "" {
		return "", fmt.Errorf("kratos public url is not configured")
	}

	whoamiURL := fmt.Sprintf("%s/sessions/whoami", baseURL)

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, whoamiURL, nil)
	if err != nil {
		return "", err
	}

	if cookie := r.Header.Get("Cookie"); cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	if auth := r.Header.Get("Authorization"); auth != "" {
		req.Header.Set("Authorization", auth)
	}
	if sessionToken := r.Header.Get("X-Session-Token"); sessionToken != "" {
		req.Header.Set("X-Session-Token", sessionToken)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("whoami returned status %d", resp.StatusCode)
	}

	var data struct {
		Identity struct {
			ID string `json:"id"`
		} `json:"identity"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}

	if data.Identity.ID == "" {
		return "", fmt.Errorf("identity id missing in whoami response")
	}

	return data.Identity.ID, nil
}

// enableCORS 添加 CORS 支持
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}

		// 当使用 credentials 时，不能使用通配符 *
		// 必须返回具体的 origin
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Cookie")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// respondJSON 返回 JSON 响应
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// ----- Hydra WeChat OIDC Broker -----

// handleHydraLogin 展示登录页面（模拟 WeChat 登录按钮）
func (s *APIServer) handleHydraLogin(w http.ResponseWriter, r *http.Request) {
	loginChallenge := r.URL.Query().Get("login_challenge")
	if loginChallenge == "" {
		http.Error(w, "missing login_challenge", http.StatusBadRequest)
		return
	}

	// 调试日志：确认 Hydra 已经重定向到自定义登录页面
	log.Printf("[Hydra][Login] Received login_challenge=%s", loginChallenge)

	// 简单 HTML 页面（真实场景应跳转微信 OAuth 扫码）
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html><html><head><title>WeChat 登录</title></head><body>
<h2>Hydra Broker - WeChat 登录</h2>
<p>模拟 WeChat 登录流程（此处应展示二维码并完成微信授权）。</p>
<form method="POST" action="/hydra/login/accept">
  <input type="hidden" name="login_challenge" value="%s" />
  <button type="submit">使用 WeChat 账号继续</button>
</form>
</body></html>`, loginChallenge)
}

// handleHydraLoginAccept 接受 Hydra 登录请求
func (s *APIServer) handleHydraLoginAccept(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	loginChallenge := r.Form.Get("login_challenge")
	// 真实场景：直接重定向到 WeChat OAuth 起点（通过我们 /wechat/auth 统一处理）
	wechatAuth := fmt.Sprintf("/wechat/auth?login_challenge=%s", url.QueryEscape(loginChallenge))
	http.Redirect(w, r, wechatAuth, http.StatusFound)
}

// handleHydraConsent 展示同意页面
func (s *APIServer) handleHydraConsent(w http.ResponseWriter, r *http.Request) {
	consentChallenge := r.URL.Query().Get("consent_challenge")
	if consentChallenge == "" {
		http.Error(w, "missing consent_challenge", http.StatusBadRequest)
		return
	}
	log.Printf("[Hydra][Consent] Received consent_challenge=%s", consentChallenge)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html><html><head><title>授权同意</title></head><body>
<h2>Hydra Broker - 授权同意</h2>
<p>确认向客户端授予请求的 OIDC 范围。</p>
<form method="POST" action="/hydra/consent/accept">
  <input type="hidden" name="consent_challenge" value="%s" />
  <button type="submit">同意授权</button>
</form>
</body></html>`, consentChallenge)
}

// handleHydraConsentAccept 接受授权同意
func (s *APIServer) handleHydraConsentAccept(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "invalid form", http.StatusBadRequest)
		return
	}
	consentChallenge := r.Form.Get("consent_challenge")
	if consentChallenge == "" {
		http.Error(w, "missing consent_challenge", http.StatusBadRequest)
		return
	}

	log.Printf("[Hydra][ConsentAccept] Accepting consent_challenge=%s", consentChallenge)

	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	acceptURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/consent/accept?consent_challenge=%s", admin, url.QueryEscape(consentChallenge))

	// 简单场景：授予全部请求的 scope/audience，并附加 ID Token claims（昵称、头像等）
	payload := map[string]interface{}{
		"grant_scope":                 []string{"openid", "profile"},
		"grant_access_token_audience": []string{},
		"remember":                    true,
		"remember_for":                3600,
		"session": map[string]interface{}{
			"id_token": map[string]interface{}{
				"nickname": "DemoUser",
				"picture":  "https://example.com/demo-avatar.png",
			},
		},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPut, acceptURL, bytes.NewReader(body))
	if err != nil {
		http.Error(w, "hydra error", http.StatusBadGateway)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.executeHydraAdminRequest(r.Context(), req)
	if err != nil {
		log.Printf("Hydra consent accept error: %v", err)
		http.Error(w, "hydra error", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		log.Printf("Hydra consent accept failed: %s", string(b))
		http.Error(w, "hydra consent accept failed", http.StatusBadGateway)
		return
	}
	var data struct {
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil || data.RedirectTo == "" {
		log.Printf("Hydra consent decode error: %v", err)
		http.Error(w, "hydra decode failed", http.StatusBadGateway)
		return
	}
	log.Printf("[Hydra][ConsentAccept] Redirecting user agent to %s", data.RedirectTo)
	http.Redirect(w, r, data.RedirectTo, http.StatusFound)
}

// ----- Web OAuth2 Endpoints (API for OneAuth Web Frontend) -----

// handleWebHydraLoginAccept Web端接受Hydra Login Challenge
// 由OneAuth Web前端 (/hydra/login页面) 在用户完成Kratos登录后调用
func (s *APIServer) handleWebHydraLoginAccept(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"error": "method not allowed",
		})
		return
	}

	// 从URL参数或请求体获取login_challenge
	loginChallenge := r.URL.Query().Get("challenge")
	if loginChallenge == "" {
		// 尝试从请求体读取
		var body struct {
			LoginChallenge string `json:"login_challenge"`
			Challenge      string `json:"challenge"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			if body.LoginChallenge != "" {
				loginChallenge = body.LoginChallenge
			} else if body.Challenge != "" {
				loginChallenge = body.Challenge
			}
		}
	}

	if loginChallenge == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "missing login_challenge",
		})
		return
	}

	log.Printf("[Web][OAuth2] Accepting login_challenge=%s", loginChallenge)

	// 检查Kratos Session获取subject
	subject, err := s.getKratosSubjectFromRequest(r)
	if err != nil {
		log.Printf("❌ Failed to get Kratos subject: %v", err)
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
			"error": "no active kratos session",
		})
		return
	}

	// 接受Hydra Login Challenge
	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	acceptURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/login/accept?login_challenge=%s",
		admin, url.QueryEscape(loginChallenge))

	payload := map[string]interface{}{
		"subject":      subject,
		"remember":     true,
		"remember_for": 3600,
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPut, acceptURL, bytes.NewReader(body))
	if err != nil {
		log.Printf("❌ Failed to create request: %v", err)
		respondJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"error": "internal server error",
		})
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.executeHydraAdminRequest(r.Context(), req)
	if err != nil {
		log.Printf("❌ Hydra login accept request failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra request failed",
		})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("❌ Hydra login accept failed: %s", string(bodyBytes))
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra login accept failed",
		})
		return
	}

	var result struct {
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.RedirectTo == "" {
		log.Printf("❌ Failed to decode Hydra response: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "invalid hydra response",
		})
		return
	}

	// 尝试获取 Kratos Session Cookie 注入到响应中 (供跨域客户端使用)
	var sessionToken string
	if cookie, err := r.Cookie("ory_kratos_session"); err == nil {
		sessionToken = cookie.Value
	}

	log.Printf("✅ Login accepted, redirecting to: %s", result.RedirectTo)
	response := map[string]interface{}{
		"redirect_to": result.RedirectTo,
	}
	if sessionToken != "" {
		response["session_token"] = sessionToken
	}
	respondJSON(w, http.StatusOK, response)
}

// buildClaimsForScopes 根据授权的 scope 列表构建 OIDC 标准 claims
// 遵循 OpenID Connect Core 1.0 规范:
//   - openid: sub (始终包含)
//   - profile: name, preferred_username, nickname, picture
//   - email: email, email_verified
//   - phone: phone_number, phone_number_verified
func buildClaimsForScopes(grantedScopes []string, traits map[string]interface{}) map[string]interface{} {
	claims := map[string]interface{}{}
	scopeSet := make(map[string]bool, len(grantedScopes))
	for _, s := range grantedScopes {
		scopeSet[s] = true
	}

	if scopeSet["profile"] {
		if name, ok := traits["name"].(string); ok && name != "" {
			claims["name"] = name
		}
		if username, ok := traits["username"].(string); ok && username != "" {
			claims["preferred_username"] = username
		}
		if displayName, ok := traits["display_name"].(string); ok && displayName != "" {
			claims["nickname"] = displayName
		}
		if avatar, ok := traits["avatar"].(string); ok && avatar != "" {
			claims["picture"] = avatar
		}
	}

	if scopeSet["email"] {
		if email, ok := traits["email"].(string); ok && email != "" {
			claims["email"] = email
			claims["email_verified"] = true
		}
	}

	if scopeSet["phone"] {
		if phone, ok := traits["phone"].(string); ok && phone != "" {
			claims["phone_number"] = phone
			claims["phone_number_verified"] = true
		}
	}

	return claims
}

// handleWebHydraConsentInfo 返回 Consent 请求详情（供前端展示授权页面）
func (s *APIServer) handleWebHydraConsentInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	consentChallenge := r.URL.Query().Get("consent_challenge")
	if consentChallenge == "" {
		consentChallenge = r.URL.Query().Get("challenge")
	}
	if consentChallenge == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing consent_challenge"})
		return
	}

	// 从 Hydra 获取 consent 请求详情
	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	getURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/consent?consent_challenge=%s",
		admin, url.QueryEscape(consentChallenge))

	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, getURL, nil)
	resp, err := s.executeHydraAdminRequest(r.Context(), req)
	if err != nil {
		log.Printf("❌ Failed to get consent request: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "hydra request failed"})
		return
	}
	defer resp.Body.Close()

	var consentReq struct {
		Subject        string   `json:"subject"`
		Skip           bool     `json:"skip"`
		RequestedScope []string `json:"requested_scope"`
		Client         struct {
			ClientID    string `json:"client_id"`
			ClientName  string `json:"client_name"`
			ClientURI   string `json:"client_uri"`
			LogoURI     string `json:"logo_uri"`
			SkipConsent bool   `json:"skip_consent"`
		} `json:"client"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&consentReq); err != nil {
		log.Printf("❌ Failed to decode consent request: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "invalid hydra response"})
		return
	}

	// 加载 scope 定义，附上描述信息
	scopes, _ := loadScopes()
	scopeMap := make(map[string]string, len(scopes))
	for _, sc := range scopes {
		scopeMap[sc.Name] = sc.Description
	}

	type scopeDetail struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	scopeDetails := make([]scopeDetail, 0, len(consentReq.RequestedScope))
	for _, name := range consentReq.RequestedScope {
		desc := scopeMap[name]
		if desc == "" {
			desc = name
		}
		scopeDetails = append(scopeDetails, scopeDetail{Name: name, Description: desc})
	}

	clientName := consentReq.Client.ClientName
	if clientName == "" {
		clientName = consentReq.Client.ClientID
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"requested_scope": consentReq.RequestedScope,
		"scope_details":   scopeDetails,
		"client": map[string]interface{}{
			"client_id":   consentReq.Client.ClientID,
			"client_name": clientName,
			"client_uri":  consentReq.Client.ClientURI,
			"logo_uri":    consentReq.Client.LogoURI,
		},
		"subject": consentReq.Subject,
		"skip":    consentReq.Skip || consentReq.Client.SkipConsent,
	})
}

// handleWebHydraConsentAccept Web端接受Hydra Consent Challenge
func (s *APIServer) handleWebHydraConsentAccept(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"error": "method not allowed",
		})
		return
	}

	// 从URL参数或请求体获取consent_challenge 和可选的 grant_scope
	consentChallenge := r.URL.Query().Get("challenge")
	var userGrantScope []string // 用户选择授权的 scope（可选）
	if consentChallenge == "" {
		var body struct {
			ConsentChallenge string   `json:"consent_challenge"`
			Challenge        string   `json:"challenge"`
			GrantScope       []string `json:"grant_scope"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			if body.ConsentChallenge != "" {
				consentChallenge = body.ConsentChallenge
			} else if body.Challenge != "" {
				consentChallenge = body.Challenge
			}
			userGrantScope = body.GrantScope
		}
	}

	if consentChallenge == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "missing consent_challenge",
		})
		return
	}

	log.Printf("[Web][OAuth2] Accepting consent_challenge=%s", consentChallenge)

	// 获取Consent Request信息
	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	getURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/consent?consent_challenge=%s",
		admin, url.QueryEscape(consentChallenge))

	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, getURL, nil)
	resp, err := s.executeHydraAdminRequest(r.Context(), req)
	if err != nil {
		log.Printf("❌ Failed to get consent request: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra request failed",
		})
		return
	}
	defer resp.Body.Close()

	var consentReq struct {
		Subject                      string   `json:"subject"`
		RequestedScope               []string `json:"requested_scope"`
		RequestedAccessTokenAudience []string `json:"requested_access_token_audience"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&consentReq); err != nil {
		log.Printf("❌ Failed to decode consent request: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "invalid hydra response",
		})
		return
	}

	// 从 Kratos 获取用户详细信息
	kratosIdentity, err := s.getKratosIdentity(r.Context(), consentReq.Subject)
	if err != nil {
		log.Printf("⚠️ 无法获取 Kratos 用户信息: %v，使用基本信息", err)
	}

	// 确定最终授权的 scope 列表
	grantedScopes := consentReq.RequestedScope
	if len(userGrantScope) > 0 {
		// 用户显式选择了 scope，校验每个都在 requested_scope 内
		requestedSet := make(map[string]bool, len(consentReq.RequestedScope))
		for _, s := range consentReq.RequestedScope {
			requestedSet[s] = true
		}
		for _, s := range userGrantScope {
			if !requestedSet[s] {
				respondJSON(w, http.StatusBadRequest, map[string]interface{}{
					"error": fmt.Sprintf("scope %q was not requested by client", s),
				})
				return
			}
		}
		// 确保 openid 始终包含（如果客户端请求了的话）
		if requestedSet["openid"] {
			hasOpenID := false
			for _, s := range userGrantScope {
				if s == "openid" {
					hasOpenID = true
					break
				}
			}
			if !hasOpenID {
				userGrantScope = append(userGrantScope, "openid")
			}
		}
		grantedScopes = userGrantScope
	}

	// 根据授权的 scope 构建 ID Token claims（OIDC 合规）
	idTokenClaims := map[string]interface{}{
		"sub": consentReq.Subject,
	}
	if kratosIdentity != nil {
		if traits, ok := kratosIdentity["traits"].(map[string]interface{}); ok {
			scopeClaims := buildClaimsForScopes(grantedScopes, traits)
			for k, v := range scopeClaims {
				idTokenClaims[k] = v
			}
		}
	}

	log.Printf("[Web][OAuth2] Granted scopes: %v, ID Token claims: %+v", grantedScopes, idTokenClaims)

	// 接受 consent 并授予用户选择的 scope
	acceptURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/consent/accept?consent_challenge=%s",
		admin, url.QueryEscape(consentChallenge))

	payload := map[string]interface{}{
		"grant_scope":                 grantedScopes,
		"grant_access_token_audience": consentReq.RequestedAccessTokenAudience,
		"remember":                    true,
		"remember_for":                3600,
		"session": map[string]interface{}{
			"access_token": idTokenClaims,
			"id_token":     idTokenClaims,
		},
	}

	body, _ := json.Marshal(payload)
	req2, _ := http.NewRequestWithContext(r.Context(), http.MethodPut, acceptURL, bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")

	resp2, err := s.executeHydraAdminRequest(r.Context(), req2)
	if err != nil {
		log.Printf("❌ Hydra consent accept request failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra request failed",
		})
		return
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp2.Body)
		log.Printf("❌ Hydra consent accept failed: %s", string(bodyBytes))
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra consent accept failed",
		})
		return
	}

	var result struct {
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&result); err != nil || result.RedirectTo == "" {
		log.Printf("❌ Failed to decode Hydra response: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "invalid hydra response",
		})
		return
	}

	log.Printf("✅ Consent accepted, redirecting to: %s", result.RedirectTo)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"redirect_to": result.RedirectTo,
	})
}

// handleWebOAuthTokenExchange exchanges a Kratos session for OAuth2 tokens without redirect.
func (s *APIServer) handleWebOAuthTokenExchange(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"error": "method not allowed",
		})
		return
	}

	var req struct {
		ClientID      string `json:"client_id"`
		RedirectURI   string `json:"redirect_uri"`
		Scope         string `json:"scope"`
		CodeVerifier  string `json:"code_verifier"`
		CodeChallenge string `json:"code_challenge"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "invalid request body",
		})
		return
	}

	clientID := strings.TrimSpace(req.ClientID)
	redirectURI := strings.TrimSpace(req.RedirectURI)
	codeVerifier := strings.TrimSpace(req.CodeVerifier)
	scope := strings.TrimSpace(req.Scope)
	codeChallenge := strings.TrimSpace(req.CodeChallenge)

	if clientID == "" || redirectURI == "" || codeVerifier == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "client_id, redirect_uri and code_verifier are required",
		})
		return
	}
	if scope == "" {
		scope = "openid profile email offline"
	}
	if codeChallenge == "" {
		challenge, err := computePKCEChallenge(codeVerifier)
		if err != nil {
			respondJSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": "invalid code_verifier",
			})
			return
		}
		codeChallenge = challenge
	}

	subject, err := s.getKratosSubjectFromRequest(r)
	if err != nil {
		log.Printf("❌ [Web][TokenExchange] No active Kratos session: %v", err)
		respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
			"error": "no active kratos session",
		})
		return
	}

	state := randomState()
	scopeList := strings.Fields(scope)
	sessionClaims := s.buildWebSessionClaims(r.Context(), subject, clientID, scopeList)

	hydraBrowser := s.newHydraBrowserClient()
	authResult, err := s.initiateHydraNativeAuth(r.Context(), hydraBrowser, clientID, redirectURI, scope, state, codeChallenge, s.config.HydraPublicURL)
	if err != nil {
		log.Printf("❌ [Web][TokenExchange] Init hydra auth failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra auth error",
		})
		return
	}

	redirectAfterLogin, err := s.acceptHydraLoginRequest(r.Context(), authResult.LoginChallenge, subject, 3600, sessionClaims)
	if err != nil {
		log.Printf("❌ [Web][TokenExchange] Accept hydra login failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra login error",
		})
		return
	}

	redirectForCode, err := s.resolveHydraAuthRedirect(r.Context(), hydraBrowser, redirectAfterLogin, authResult.Cookies, authResult.HydraBaseURL, authResult.PublicHost, authResult.PublicScheme)
	if err != nil {
		log.Printf("❌ [Web][TokenExchange] Follow login redirect failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra login redirect error",
		})
		return
	}

	redirectURL, err := url.Parse(redirectForCode)
	if err != nil {
		log.Printf("❌ [Web][TokenExchange] Parse login redirect failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra login redirect error",
		})
		return
	}

	query := redirectURL.Query()
	consentChallenge := query.Get("consent_challenge")
	if consentChallenge != "" {
		redirectAfterConsent, err := s.acceptHydraConsentRequest(r.Context(), consentChallenge, scopeList, 3600, sessionClaims)
		if err != nil {
			log.Printf("❌ [Web][TokenExchange] Accept hydra consent failed: %v", err)
			respondJSON(w, http.StatusBadGateway, map[string]interface{}{
				"error": "hydra consent error",
			})
			return
		}
		redirectForCode, err = s.resolveHydraAuthRedirect(r.Context(), hydraBrowser, redirectAfterConsent, authResult.Cookies, authResult.HydraBaseURL, authResult.PublicHost, authResult.PublicScheme)
		if err != nil {
			log.Printf("❌ [Web][TokenExchange] Follow consent redirect failed: %v", err)
			respondJSON(w, http.StatusBadGateway, map[string]interface{}{
				"error": "hydra consent redirect error",
			})
			return
		}
		redirectURL, err = url.Parse(redirectForCode)
		if err != nil {
			log.Printf("❌ [Web][TokenExchange] Parse consent redirect failed: %v", err)
			respondJSON(w, http.StatusBadGateway, map[string]interface{}{
				"error": "hydra consent redirect error",
			})
			return
		}
		query = redirectURL.Query()
	}

	if hydraErr := query.Get("error"); hydraErr != "" {
		desc := query.Get("error_description")
		log.Printf("❌ [Web][TokenExchange] Hydra error after login: %s %s", hydraErr, desc)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra returned error after login",
		})
		return
	}

	code, redirectState, err := extractCodeAndState(redirectForCode)
	if err != nil {
		log.Printf("❌ [Web][TokenExchange] Parse hydra code failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra callback error",
		})
		return
	}
	if redirectState != state {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "state mismatch",
		})
		return
	}

	tokenPayload, err := s.exchangeHydraCodeForToken(r.Context(), clientID, code, codeVerifier, redirectURI)
	if err != nil {
		log.Printf("❌ [Web][TokenExchange] Exchange hydra token failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra token error",
		})
		return
	}

	tokenPayload["subject"] = subject

	// 尝试获取 Kratos Session Cookie 注入到响应中 (供跨域客户端使用)
	if cookie, err := r.Cookie("ory_kratos_session"); err == nil {
		tokenPayload["session_token"] = cookie.Value
	}

	respondJSON(w, http.StatusOK, tokenPayload)
}

func (s *APIServer) buildWebSessionClaims(ctx context.Context, subject, clientID string, scopes []string) map[string]interface{} {
	claims := map[string]interface{}{
		"sub":       subject,
		"client_id": clientID,
		"channel":   "web_session",
	}

	kratosIdentity, err := s.getKratosIdentity(ctx, subject)
	if err != nil {
		log.Printf("⚠️  [Web][TokenExchange] Failed to fetch Kratos identity: %v", err)
		return claims
	}
	if traits, ok := kratosIdentity["traits"].(map[string]interface{}); ok {
		scopeClaims := buildClaimsForScopes(scopes, traits)
		for k, v := range scopeClaims {
			claims[k] = v
		}
	}
	return claims
}

// handleHydraConsentReject Web端拒绝Hydra Consent Challenge
func (s *APIServer) handleHydraConsentReject(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"error": "method not allowed",
		})
		return
	}

	consentChallenge := r.URL.Query().Get("challenge")
	if consentChallenge == "" {
		var body struct {
			ConsentChallenge string `json:"consent_challenge"`
			Challenge        string `json:"challenge"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			if body.ConsentChallenge != "" {
				consentChallenge = body.ConsentChallenge
			} else if body.Challenge != "" {
				consentChallenge = body.Challenge
			}
		}
	}

	if consentChallenge == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "missing consent_challenge",
		})
		return
	}

	log.Printf("[Web][OAuth2] Rejecting consent_challenge=%s", consentChallenge)

	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	rejectURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/consent/reject?consent_challenge=%s",
		admin, url.QueryEscape(consentChallenge))

	payload := map[string]interface{}{
		"error":             "access_denied",
		"error_description": "The resource owner denied the request",
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(r.Context(), http.MethodPut, rejectURL, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.executeHydraAdminRequest(r.Context(), req)
	if err != nil {
		log.Printf("❌ Hydra consent reject request failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "hydra request failed",
		})
		return
	}
	defer resp.Body.Close()

	var result struct {
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.RedirectTo == "" {
		log.Printf("❌ Failed to decode Hydra response: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{
			"error": "invalid hydra response",
		})
		return
	}

	log.Printf("✅ Consent rejected, redirecting to: %s", result.RedirectTo)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"redirect_to": result.RedirectTo,
	})
}

// handleWebHydraLogoutInfo 返回 Logout 请求详情（供前端展示登出确认页面）
func (s *APIServer) handleWebHydraLogoutInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	logoutChallenge := r.URL.Query().Get("logout_challenge")
	if logoutChallenge == "" {
		logoutChallenge = r.URL.Query().Get("challenge")
	}
	if logoutChallenge == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing logout_challenge"})
		return
	}

	// 从 Hydra 获取 logout 请求详情
	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	getURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/logout?logout_challenge=%s",
		admin, url.QueryEscape(logoutChallenge))

	req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, getURL, nil)
	resp, err := s.executeHydraAdminRequest(r.Context(), req)
	if err != nil {
		log.Printf("❌ Failed to get logout request: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "hydra request failed"})
		return
	}
	defer resp.Body.Close()

	var logoutReq struct {
		Subject  string `json:"subject"`
		ClientID string `json:"client_id"`
		Client   struct {
			ClientID         string `json:"client_id"`
			ClientName       string `json:"client_name"`
			SkipLogoutConsent bool  `json:"skip_logout_consent"`
		} `json:"client"`
		RPInitiated bool `json:"rp_initiated"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&logoutReq); err != nil {
		log.Printf("❌ Failed to decode logout request: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "invalid hydra response"})
		return
	}

	clientName := logoutReq.Client.ClientName
	if clientName == "" {
		clientName = logoutReq.Client.ClientID
	}
	if clientName == "" {
		clientName = logoutReq.ClientID
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"subject":      logoutReq.Subject,
		"client_name":  clientName,
		"rp_initiated": logoutReq.RPInitiated,
		"skip":         logoutReq.Client.SkipLogoutConsent,
	})
}

// handleWebHydraLogoutAccept Web端接受 Hydra Logout Challenge
func (s *APIServer) handleWebHydraLogoutAccept(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{"error": "method not allowed"})
		return
	}

	logoutChallenge := r.URL.Query().Get("challenge")
	if logoutChallenge == "" {
		var body struct {
			LogoutChallenge string `json:"logout_challenge"`
			Challenge       string `json:"challenge"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err == nil {
			if body.LogoutChallenge != "" {
				logoutChallenge = body.LogoutChallenge
			} else if body.Challenge != "" {
				logoutChallenge = body.Challenge
			}
		}
	}

	if logoutChallenge == "" {
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "missing logout_challenge"})
		return
	}

	log.Printf("[Web][OAuth2] Accepting logout_challenge=%s", logoutChallenge)

	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	acceptURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/logout/accept?logout_challenge=%s",
		admin, url.QueryEscape(logoutChallenge))

	req, _ := http.NewRequestWithContext(r.Context(), http.MethodPut, acceptURL, nil)
	resp, err := s.executeHydraAdminRequest(r.Context(), req)
	if err != nil {
		log.Printf("❌ Hydra logout accept request failed: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "hydra request failed"})
		return
	}
	defer resp.Body.Close()

	var result struct {
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.RedirectTo == "" {
		log.Printf("❌ Failed to decode Hydra logout response: %v", err)
		respondJSON(w, http.StatusBadGateway, map[string]interface{}{"error": "invalid hydra response"})
		return
	}

	log.Printf("✅ Logout accepted, redirecting to: %s", result.RedirectTo)
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"redirect_to": result.RedirectTo,
	})
}

// getKratosSubjectFromRequest 从请求中获取Kratos Session的Subject (Identity ID)
func (s *APIServer) getKratosSubjectFromRequest(r *http.Request) (string, error) {
	// 调用Kratos whoami端点检查Session
	kratosURL := strings.TrimSuffix(s.config.KratosPublicURL, "/")
	whoamiURL := fmt.Sprintf("%s/sessions/whoami", kratosURL)

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, whoamiURL, nil)
	if err != nil {
		return "", err
	}

	// 复制Cookie到Kratos请求
	for _, cookie := range r.Cookies() {
		req.AddCookie(cookie)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("kratos whoami request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("kratos session not active: status=%d", resp.StatusCode)
	}

	var session struct {
		ID       string `json:"id"`
		Active   bool   `json:"active"`
		Identity struct {
			ID string `json:"id"`
		} `json:"identity"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return "", fmt.Errorf("failed to decode kratos session: %w", err)
	}

	if !session.Active || session.Identity.ID == "" {
		return "", fmt.Errorf("kratos session not active or missing identity")
	}

	return session.Identity.ID, nil
}

// getKratosIdentity 通过 Identity ID 获取完整的用户信息
func (s *APIServer) getKratosIdentity(ctx context.Context, identityID string) (map[string]interface{}, error) {
	// 调用 Kratos Admin API 获取 Identity
	kratosAdminURL := strings.TrimSuffix(s.config.KratosAdminURL, "/")
	identityURL := fmt.Sprintf("%s/admin/identities/%s", kratosAdminURL, identityID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, identityURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kratos identity request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kratos identity not found: status=%d", resp.StatusCode)
	}

	var identity map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&identity); err != nil {
		return nil, fmt.Errorf("failed to decode kratos identity: %w", err)
	}

	return identity, nil
}

// ----- Native OAuth (WeChat Mini Program) -----

// handleNativeWeChat handles POST /oauth/native/wechat to drive a complete OAuth2 login flow.
func (s *APIServer) handleNativeWeChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.config.NativeOAuth == nil || s.config.NativeOAuth.ClientID == "" {
		http.Error(w, "native oauth not configured", http.StatusServiceUnavailable)
		return
	}
	if s.config.WeChatMini == nil || s.config.WeChatMini.AppID == "" || s.config.WeChatMini.AppSecret == "" {
		http.Error(w, "wechat mini config missing", http.StatusServiceUnavailable)
		return
	}

	var req struct {
		ClientID      string `json:"client_id"`
		JSCode        string `json:"js_code"`
		CodeVerifier  string `json:"code_verifier"`
		CodeChallenge string `json:"code_challenge"`
		Scope         string `json:"scope"`
		DeviceInfo    string `json:"device_info"`
		PhoneCode     string `json:"phone_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	clientID := req.ClientID
	if clientID == "" {
		clientID = s.config.NativeOAuth.ClientID
	}
	if clientID != s.config.NativeOAuth.ClientID {
		http.Error(w, "mismatched client_id", http.StatusForbidden)
		return
	}
	if req.JSCode == "" || req.CodeVerifier == "" {
		http.Error(w, "missing js_code/code_verifier", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.PhoneCode) == "" {
		http.Error(w, "missing phone_code", http.StatusBadRequest)
		return
	}
	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		scope = s.config.NativeOAuth.Scope
	}
	codeChallenge := strings.TrimSpace(req.CodeChallenge)
	if codeChallenge == "" {
		challenge, err := computePKCEChallenge(req.CodeVerifier)
		if err != nil {
			http.Error(w, "invalid code_verifier", http.StatusBadRequest)
			return
		}
		codeChallenge = challenge
	}

	session, err := s.exchangeMiniProgramCode(r.Context(), req.JSCode)
	if err != nil {
		log.Printf("wechat mini exchange failed: %v", err)
		http.Error(w, "wechat exchange failed", http.StatusBadGateway)
		return
	}

	phoneInfo, err := s.fetchMiniProgramPhoneNumber(r.Context(), req.PhoneCode)
	if err != nil {
		log.Printf("wechat mini phone fetch failed: %v", err)
		http.Error(w, "wechat phone fetch failed", http.StatusBadGateway)
		return
	}

	subject := buildWeChatSubject("wechat-mini", session.UnionID, session.OpenID)
	state := randomState()
	scopeList := strings.Fields(scope)
	sessionClaims := map[string]interface{}{
		"wechat_openid":  session.OpenID,
		"wechat_unionid": session.UnionID,
		"channel":        "wechat_mini",
		"client_id":      clientID,
	}
	if req.DeviceInfo != "" {
		sessionClaims["device_info"] = req.DeviceInfo
	}
	if phoneInfo != nil && phoneInfo.PhoneNumber != "" {
		sessionClaims["phone_number"] = phoneInfo.PhoneNumber
		sessionClaims["phone_number_raw"] = phoneInfo.RawPhoneNumber
		sessionClaims["phone_pure_number"] = phoneInfo.PurePhoneNumber
		sessionClaims["phone_country_code"] = phoneInfo.CountryCode
	}

	hydraBrowser := s.newHydraBrowserClient()
	nativeURL := s.nativeHydraURL()

	authResult, err := s.initiateHydraNativeAuth(r.Context(), hydraBrowser, clientID, s.config.NativeOAuth.RedirectURI, scope, state, codeChallenge, nativeURL)
	if err != nil {
		log.Printf("init hydra auth failed: %v", err)
		http.Error(w, "hydra auth error", http.StatusBadGateway)
		return
	}

	redirectAfterLogin, err := s.acceptHydraLoginRequest(r.Context(), authResult.LoginChallenge, subject, s.config.NativeOAuth.RememberFor, sessionClaims)
	if err != nil {
		log.Printf("accept hydra login failed: %v", err)
		http.Error(w, "hydra login error", http.StatusBadGateway)
		return
	}
	log.Printf("[Hydra][NativeLogin] redirect after login: %s", redirectAfterLogin)

	redirectForCode, err := s.resolveHydraAuthRedirect(r.Context(), hydraBrowser, redirectAfterLogin, authResult.Cookies, authResult.HydraBaseURL, authResult.PublicHost, authResult.PublicScheme)
	if err != nil {
		log.Printf("follow hydra login redirect failed: %v", err)
		http.Error(w, "hydra login redirect error", http.StatusBadGateway)
		return
	}

	redirectURL, err := url.Parse(redirectForCode)
	if err != nil {
		log.Printf("parse hydra login redirect failed: %v", err)
		http.Error(w, "hydra login redirect error", http.StatusBadGateway)
		return
	}

	query := redirectURL.Query()
	consentChallenge := query.Get("consent_challenge")
	if consentChallenge != "" {
		log.Printf("[Hydra][NativeLogin] consent required, challenge=%s", consentChallenge)
		redirectAfterConsent, err := s.acceptHydraConsentRequest(r.Context(), consentChallenge, scopeList, s.config.NativeOAuth.RememberFor, sessionClaims)
		if err != nil {
			log.Printf("accept hydra consent failed: %v", err)
			http.Error(w, "hydra consent error", http.StatusBadGateway)
			return
		}
		redirectForCode, err = s.resolveHydraAuthRedirect(r.Context(), hydraBrowser, redirectAfterConsent, authResult.Cookies, authResult.HydraBaseURL, authResult.PublicHost, authResult.PublicScheme)
		if err != nil {
			log.Printf("follow hydra consent redirect failed: %v", err)
			http.Error(w, "hydra consent redirect error", http.StatusBadGateway)
			return
		}
		redirectURL, err = url.Parse(redirectForCode)
		if err != nil {
			log.Printf("parse hydra consent redirect failed: %v", err)
			http.Error(w, "hydra consent redirect error", http.StatusBadGateway)
			return
		}
		query = redirectURL.Query()
	} else {
		log.Printf("[Hydra][NativeLogin] consent not required; continuing with login redirect")
	}

	if hydraErr := query.Get("error"); hydraErr != "" {
		desc := query.Get("error_description")
		log.Printf("hydra returned error after login: %s %s", hydraErr, desc)
		http.Error(w, "hydra returned error after login", http.StatusBadGateway)
		return
	}
	code, redirectState, err := extractCodeAndState(redirectForCode)
	if err != nil {
		log.Printf("parse hydra code failed: %v", err)
		http.Error(w, "hydra callback error", http.StatusBadGateway)
		return
	}
	if redirectState != state {
		http.Error(w, "state mismatch", http.StatusBadRequest)
		return
	}

	tokenPayload, err := s.exchangeHydraCodeForToken(r.Context(), clientID, code, req.CodeVerifier, s.config.NativeOAuth.RedirectURI)
	if err != nil {
		log.Printf("exchange hydra token failed: %v", err)
		http.Error(w, "hydra token error", http.StatusBadGateway)
		return
	}

	tokenPayload["subject"] = subject
	tokenPayload["wechat_unionid"] = session.UnionID
	tokenPayload["wechat_openid"] = session.OpenID
	if phoneInfo != nil {
		tokenPayload["phone_number"] = phoneInfo.PhoneNumber
		tokenPayload["phone_country_code"] = phoneInfo.CountryCode
		tokenPayload["phone_pure_number"] = phoneInfo.PurePhoneNumber
	}

	respondJSON(w, http.StatusOK, tokenPayload)
}

// handleNativeCLI handles POST /oauth/native/cli for CLI tool password-based OAuth2 login.
func (s *APIServer) handleNativeCLI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.config.NativeOAuth == nil || s.config.NativeOAuth.CLIClientID == "" {
		http.Error(w, "cli oauth not configured", http.StatusServiceUnavailable)
		return
	}

	var req struct {
		ClientID     string `json:"client_id"`
		Username     string `json:"username"`
		Password     string `json:"password"`
		CodeVerifier string `json:"code_verifier"`
		Scope        string `json:"scope"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	clientID := req.ClientID
	if clientID == "" {
		clientID = s.config.NativeOAuth.CLIClientID
	}
	if clientID != s.config.NativeOAuth.CLIClientID {
		http.Error(w, "mismatched client_id", http.StatusForbidden)
		return
	}
	if req.Username == "" || req.Password == "" || req.CodeVerifier == "" {
		http.Error(w, "missing username/password/code_verifier", http.StatusBadRequest)
		return
	}
	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		scope = s.config.NativeOAuth.Scope
	}

	// 1. 通过 Kratos 验证用户名密码
	identity, err := s.authenticateWithKratos(r.Context(), req.Username, req.Password)
	if err != nil {
		log.Printf("CLI login authentication failed: %v", err)
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		return
	}

	// 2. 构建 subject 和 session claims
	subject := identity.ID
	sessionClaims := map[string]interface{}{
		"channel":   "cli",
		"client_id": clientID,
		"username":  req.Username,
	}
	if identity.Traits != nil {
		sessionClaims["traits"] = identity.Traits
		// Promote phone/email/name to top-level so Hydra /userinfo returns them as OIDC claims.
		if phone, ok := identity.Traits["phone"].(string); ok && phone != "" {
			sessionClaims["phone_number"] = phone
		}
		if email, ok := identity.Traits["email"].(string); ok && email != "" {
			sessionClaims["email"] = email
		}
		if displayName, ok := identity.Traits["display_name"].(string); ok && displayName != "" {
			sessionClaims["name"] = displayName
		} else if uname, ok := identity.Traits["username"].(string); ok && uname != "" {
			sessionClaims["name"] = uname
		}
	}

	// 3. 计算 PKCE challenge
	codeChallenge, err := computePKCEChallenge(req.CodeVerifier)
	if err != nil {
		http.Error(w, "invalid code_verifier", http.StatusBadRequest)
		return
	}

	// 4. 发起 Hydra OAuth2 授权流程
	state := randomState()
	hydraBrowser := s.newHydraBrowserClient()
	nativeURL := s.nativeHydraURL()

	authResult, err := s.initiateHydraNativeAuth(r.Context(), hydraBrowser, clientID, s.config.NativeOAuth.RedirectURI, scope, state, codeChallenge, nativeURL)
	if err != nil {
		log.Printf("init hydra auth failed: %v", err)
		http.Error(w, "hydra auth error", http.StatusBadGateway)
		return
	}

	// 5. 接受 login request
	redirectAfterLogin, err := s.acceptHydraLoginRequest(r.Context(), authResult.LoginChallenge, subject, s.config.NativeOAuth.RememberFor, sessionClaims)
	if err != nil {
		log.Printf("accept hydra login failed: %v", err)
		http.Error(w, "hydra login error", http.StatusBadGateway)
		return
	}

	// 6. 跟随重定向获取 consent challenge 或 code
	redirectForCode, err := s.resolveHydraAuthRedirect(r.Context(), hydraBrowser, redirectAfterLogin, authResult.Cookies, authResult.HydraBaseURL, authResult.PublicHost, authResult.PublicScheme)
	if err != nil {
		log.Printf("follow hydra login redirect failed: %v", err)
		http.Error(w, "hydra login redirect error", http.StatusBadGateway)
		return
	}

	redirectURL, err := url.Parse(redirectForCode)
	if err != nil {
		log.Printf("parse hydra login redirect failed: %v", err)
		http.Error(w, "hydra login redirect error", http.StatusBadGateway)
		return
	}

	query := redirectURL.Query()
	consentChallenge := query.Get("consent_challenge")
	if consentChallenge != "" {
		// 7. 接受 consent request
		scopeList := strings.Fields(scope)
		redirectAfterConsent, err := s.acceptHydraConsentRequest(r.Context(), consentChallenge, scopeList, s.config.NativeOAuth.RememberFor, sessionClaims)
		if err != nil {
			log.Printf("accept hydra consent failed: %v", err)
			http.Error(w, "hydra consent error", http.StatusBadGateway)
			return
		}
		redirectForCode, err = s.resolveHydraAuthRedirect(r.Context(), hydraBrowser, redirectAfterConsent, authResult.Cookies, authResult.HydraBaseURL, authResult.PublicHost, authResult.PublicScheme)
		if err != nil {
			log.Printf("follow hydra consent redirect failed: %v", err)
			http.Error(w, "hydra consent redirect error", http.StatusBadGateway)
			return
		}
		redirectURL, err = url.Parse(redirectForCode)
		if err != nil {
			log.Printf("parse hydra consent redirect failed: %v", err)
			http.Error(w, "hydra consent redirect error", http.StatusBadGateway)
			return
		}
		query = redirectURL.Query()
	}

	// 8. 提取 authorization code
	if hydraErr := query.Get("error"); hydraErr != "" {
		desc := query.Get("error_description")
		log.Printf("hydra returned error after login: %s %s", hydraErr, desc)
		http.Error(w, "hydra returned error after login", http.StatusBadGateway)
		return
	}
	code, redirectState, err := extractCodeAndState(redirectForCode)
	if err != nil {
		log.Printf("parse hydra code failed: %v", err)
		http.Error(w, "hydra callback error", http.StatusBadGateway)
		return
	}
	if redirectState != state {
		http.Error(w, "state mismatch", http.StatusBadRequest)
		return
	}

	// 9. 交换 code 获取 tokens
	tokenPayload, err := s.exchangeHydraCodeForToken(r.Context(), clientID, code, req.CodeVerifier, s.config.NativeOAuth.RedirectURI)
	if err != nil {
		log.Printf("exchange hydra token failed: %v", err)
		http.Error(w, "hydra token error", http.StatusBadGateway)
		return
	}

	// 10. 添加额外信息
	tokenPayload["subject"] = subject
	tokenPayload["username"] = req.Username

	respondJSON(w, http.StatusOK, tokenPayload)
}

// handleNativeSession returns the introspection payload for the provided bearer token.
func (s *APIServer) handleNativeSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.config.TokenIntrospection == nil || !s.config.TokenIntrospection.Enabled {
		http.Error(w, "token introspection disabled", http.StatusServiceUnavailable)
		return
	}
	token := extractBearerToken(r.Header.Get("Authorization"))
	if token == "" {
		http.Error(w, "missing bearer token", http.StatusUnauthorized)
		return
	}

	payload, err := s.introspectToken(r.Context(), token)
	if err != nil {
		log.Printf("introspection error: %v", err)
		http.Error(w, "introspection failed", http.StatusBadGateway)
		return
	}
	respondJSON(w, http.StatusOK, payload)
}

// handleTokenVerify allows backend services to POST a token and receive Hydra introspection results.
func (s *APIServer) handleTokenVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.config.TokenIntrospection == nil || !s.config.TokenIntrospection.Enabled {
		http.Error(w, "token introspection disabled", http.StatusServiceUnavailable)
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Token) == "" {
		http.Error(w, "token is required", http.StatusBadRequest)
		return
	}

	payload, err := s.introspectToken(r.Context(), req.Token)
	if err != nil {
		log.Printf("introspection error: %v", err)
		http.Error(w, "introspection failed", http.StatusBadGateway)
		return
	}
	respondJSON(w, http.StatusOK, payload)
}

// handleOAuthRefresh 统一的 OAuth2 Token 刷新端点
// 供所有产品 (Synnovator, Product2, Product3...) 调用
func (s *APIServer) handleOAuthRefresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4001,
				"message": "Method not allowed",
			},
		})
		return
	}

	// 解析请求体
	var req struct {
		RefreshToken string `json:"refresh_token"`
		ClientID     string `json:"client_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ [OAuth Refresh] Invalid request body: %v", err)
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4002,
				"message": "Invalid request format",
			},
		})
		return
	}

	refreshToken := strings.TrimSpace(req.RefreshToken)
	clientID := strings.TrimSpace(req.ClientID)
	if refreshToken == "" {
		log.Printf("⚠️  [OAuth Refresh] Missing refresh_token")
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4003,
				"message": "refresh_token is required",
			},
		})
		return
	}

	// 验证 refresh_token 格式 (Hydra tokens start with "ory_rt_")
	if !strings.HasPrefix(refreshToken, "ory_rt_") {
		log.Printf("⚠️  [OAuth Refresh] Invalid refresh_token format")
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4004,
				"message": "Invalid refresh_token format",
			},
		})
		return
	}

	if clientID != "" {
		log.Printf("🔄 [OAuth Refresh] Refreshing token for client=%s (origin: %s)", clientID, r.Header.Get("Origin"))
	} else {
		log.Printf("🔄 [OAuth Refresh] Refreshing token for client (origin: %s)", r.Header.Get("Origin"))
	}

	// 调用 Hydra Token Endpoint 刷新 token
	tokenResponse, err := s.refreshHydraToken(r.Context(), refreshToken, clientID)
	if err != nil {
		log.Printf("❌ [OAuth Refresh] Hydra token refresh failed: %v", err)

		// 根据错误类型返回不同的错误码
		if strings.Contains(err.Error(), "invalid_grant") || strings.Contains(err.Error(), "token not found") {
			respondJSON(w, http.StatusUnauthorized, map[string]interface{}{
				"error": map[string]interface{}{
					"code":    2002,
					"message": "Invalid or expired refresh token",
					"details": "invalid_token",
				},
			})
		} else {
			respondJSON(w, http.StatusInternalServerError, map[string]interface{}{
				"error": map[string]interface{}{
					"code":    5001,
					"message": "Token refresh failed",
					"details": err.Error(),
				},
			})
		}
		return
	}

	log.Printf("✅ [OAuth Refresh] Token refreshed successfully")

	// 返回新的 tokens
	respondJSON(w, http.StatusOK, tokenResponse)
}

// refreshHydraToken 调用 Hydra Token Endpoint 刷新 access token
func (s *APIServer) refreshHydraToken(ctx context.Context, refreshToken, clientID string) (map[string]interface{}, error) {
	publicURL := strings.TrimSuffix(s.config.HydraPublicURL, "/")
	tokenEndpoint := fmt.Sprintf("%s/oauth2/token", publicURL)

	// 构建请求参数
	formData := url.Values{}
	formData.Set("grant_type", "refresh_token")
	formData.Set("refresh_token", refreshToken)
	if strings.TrimSpace(clientID) != "" {
		formData.Set("client_id", clientID)
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenEndpoint, strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("hydra request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	// 检查 HTTP 状态码
	if resp.StatusCode != http.StatusOK {
		var errorResp struct {
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}
		json.Unmarshal(bodyBytes, &errorResp)

		if errorResp.Error != "" {
			return nil, fmt.Errorf("hydra error: %s - %s", errorResp.Error, errorResp.ErrorDescription)
		}
		return nil, fmt.Errorf("hydra returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// 解析成功响应
	var tokenResponse map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &tokenResponse); err != nil {
		return nil, fmt.Errorf("parse token response failed: %w", err)
	}

	// 验证必需字段
	if tokenResponse["access_token"] == nil {
		return nil, fmt.Errorf("access_token missing in response")
	}

	return tokenResponse, nil
}

// handleOAuthLogout 统一的 OAuth2 登出端点
// 供所有产品调用，完成：1. 撤销 Hydra Tokens  2. 清除 Kratos Session
// 支持跨域场景：可以在请求体中传递 session_token 作为 Cookie 的替代方案
func (s *APIServer) handleOAuthLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondJSON(w, http.StatusMethodNotAllowed, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4001,
				"message": "Method not allowed",
			},
		})
		return
	}

	// 解析请求体
	var req struct {
		AccessToken  string `json:"access_token"`  // 可选
		RefreshToken string `json:"refresh_token"` // 可选
		SessionToken string `json:"session_token"` // 可选: Kratos session token (用于跨域场景)
		ClientID     string `json:"client_id"`     // 可选
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("❌ [OAuth Logout] Invalid request body: %v", err)
		respondJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": map[string]interface{}{
				"code":    4002,
				"message": "Invalid request format",
			},
		})
		return
	}

	log.Printf("🚪 [OAuth Logout] Processing logout request (origin: %s, client_id: %s)", r.Header.Get("Origin"), req.ClientID)

	var errors []string

	// 1. 撤销 Hydra Tokens (如果提供)
	if req.AccessToken != "" {
		if err := s.revokeHydraToken(r.Context(), req.AccessToken, req.ClientID); err != nil {
			log.Printf("⚠️  [OAuth Logout] Failed to revoke access_token: %v", err)
			errors = append(errors, "access_token revocation failed")
		} else {
			log.Printf("✅ [OAuth Logout] Access token revoked")
		}
	}

	if req.RefreshToken != "" {
		if err := s.revokeHydraToken(r.Context(), req.RefreshToken, req.ClientID); err != nil {
			log.Printf("⚠️  [OAuth Logout] Failed to revoke refresh_token: %v", err)
			errors = append(errors, "refresh_token revocation failed")
		} else {
			log.Printf("✅ [OAuth Logout] Refresh token revoked")
		}
	}

	// 2. 清除 Kratos Session
	var sessionToken string

	// 优先使用请求体中的 session_token (支持跨域场景)
	if req.SessionToken != "" {
		sessionToken = req.SessionToken
		log.Printf("🔑 [OAuth Logout] Using session_token from request body (cross-origin scenario)")
	} else {
		// 回退到 Cookie 方式 (同域场景)
		sessionCookie, err := r.Cookie("ory_kratos_session")
		if err == nil && sessionCookie.Value != "" {
			sessionToken = sessionCookie.Value
			log.Printf("🍪 [OAuth Logout] Using session from cookie (same-origin scenario)")
		}
	}

	if sessionToken != "" {
		// 获取客户端 IP (移除端口号)
		clientIP := r.RemoteAddr
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			clientIP = host
		}

		// 调用 Kratos Logout API
		// 传递 request header (包含 User-Agent) 和 clientIP 以通过 session 检查
		if err := s.kratosClient.RevokeSession(r.Context(), sessionToken, r.Header, clientIP); err != nil {
			log.Printf("⚠️  [OAuth Logout] Failed to revoke Kratos session: %v", err)
			errors = append(errors, "session revocation failed")
		} else {
			log.Printf("✅ [OAuth Logout] Kratos session revoked")
		}

		// 清除 Kratos Session Cookie (如果存在)
		http.SetCookie(w, &http.Cookie{
			Name:     "ory_kratos_session",
			Value:    "",
			Path:     "/",
			MaxAge:   -1,
			HttpOnly: true,
			Secure:   r.TLS != nil,
			SameSite: http.SameSiteLaxMode,
		})
	} else {
		log.Printf("ℹ️  [OAuth Logout] No session token provided (neither in body nor cookie)")
	}

	// 3. 返回结果
	if len(errors) > 0 {
		log.Printf("⚠️  [OAuth Logout] Logout completed with warnings: %v", errors)
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success":  true,
			"message":  "Logout completed with warnings",
			"warnings": errors,
		})
	} else {
		log.Printf("✅ [OAuth Logout] Logout completed successfully")
		respondJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"message": "Logout successful",
		})
	}
}

// handleRedirectLogout 重定向式登出 (标准 OIDC 模式)
// 外部客户端通过重定向到此端点完成登出，登出完成后重定向回客户端
// 这是推荐的登出方式，因为用户在 OneAuth 域名上，Cookie 自然可用
// handleRedirectLogout 重定向式登出
// 用于撤销 Kratos Session，OAuth2 tokens 应通过 POST /api/oauth/logout 撤销
func (s *APIServer) handleRedirectLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	postLogoutRedirectURI := r.URL.Query().Get("post_logout_redirect_uri")

	log.Printf("🚪 [Redirect Logout] Processing request, redirect_uri: %s", postLogoutRedirectURI)

	// 1. 撤销 Kratos Session (Cookie 在同域下自动可用)
	sessionCookie, err := r.Cookie("ory_kratos_session")
	if err == nil && sessionCookie.Value != "" {
		clientIP := r.RemoteAddr
		if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			clientIP = host
		}

		if err := s.kratosClient.RevokeSession(r.Context(), sessionCookie.Value, r.Header, clientIP); err != nil {
			log.Printf("⚠️  [Redirect Logout] Failed to revoke Kratos session: %v", err)
		} else {
			log.Printf("✅ [Redirect Logout] Kratos session revoked")
		}
	} else {
		log.Printf("ℹ️  [Redirect Logout] No Kratos session cookie found")
	}

	// 2. 清除 Kratos Session Cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "ory_kratos_session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})

	log.Printf("✅ [Redirect Logout] Logout completed")

	// 3. 重定向回客户端
	if postLogoutRedirectURI != "" {
		log.Printf("🔄 [Redirect Logout] Redirecting to: %s", postLogoutRedirectURI)
		http.Redirect(w, r, postLogoutRedirectURI, http.StatusFound)
		return
	}

	// 如果没有提供重定向 URI，返回简单的成功页面
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <title>登出成功</title>
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; display: flex; justify-content: center; align-items: center; min-height: 100vh; margin: 0; background: #f5f5f5; }
        .card { background: white; padding: 40px; border-radius: 8px; box-shadow: 0 2px 10px rgba(0,0,0,0.1); text-align: center; }
        h1 { color: #52c41a; margin-bottom: 16px; }
        p { color: #666; }
    </style>
</head>
<body>
    <div class="card">
        <h1>✓ 登出成功</h1>
        <p>您已安全退出登录</p>
    </div>
</body>
</html>`))
}

// revokeHydraToken 撤销 Hydra Token (Access Token 或 Refresh Token)
func (s *APIServer) revokeHydraToken(ctx context.Context, token, clientID string) error {
	publicURL := strings.TrimSuffix(s.config.HydraPublicURL, "/")
	revokeEndpoint := fmt.Sprintf("%s/oauth2/revoke", publicURL)

	// 构建请求参数 (application/x-www-form-urlencoded)
	formData := url.Values{}
	formData.Set("token", token)
	if clientID != "" {
		formData.Set("client_id", clientID)
	}

	// 创建请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, revokeEndpoint, strings.NewReader(formData.Encode()))
	if err != nil {
		return fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 发送请求
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("hydra request failed: %w", err)
	}
	defer resp.Body.Close()

	// Hydra Revoke 端点可能返回 200 或 204
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("hydra returned status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	return nil
}

func (s *APIServer) exchangeMiniProgramCode(ctx context.Context, jsCode string) (*miniProgramSession, error) {
	cfg := s.config.WeChatMini
	if cfg == nil {
		return nil, fmt.Errorf("wechat mini not configured")
	}
	endpoint := fmt.Sprintf("https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		url.QueryEscape(cfg.AppID), url.QueryEscape(cfg.AppSecret), url.QueryEscape(jsCode))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var data struct {
		OpenID     string `json:"openid"`
		UnionID    string `json:"unionid"`
		SessionKey string `json:"session_key"`
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if data.ErrCode != 0 {
		return nil, fmt.Errorf("wechat error %d: %s", data.ErrCode, data.ErrMsg)
	}
	if data.OpenID == "" {
		return nil, fmt.Errorf("wechat response missing openid")
	}
	return &miniProgramSession{
		OpenID:     data.OpenID,
		UnionID:    data.UnionID,
		SessionKey: data.SessionKey,
	}, nil
}

// hydraNativeAuthResult holds the result of initiateHydraNativeAuth, including
// cookies from Hydra that must be forwarded in subsequent redirect-following requests.
type hydraNativeAuthResult struct {
	LoginChallenge string
	Cookies        []*http.Cookie // CSRF cookies from Hydra's initial /oauth2/auth response
	PublicHost     string         // e.g. "one-auth.h2os.cloud" — used to set Host header on follow-up requests
	PublicScheme   string         // e.g. "https"
	HydraBaseURL   string         // the Hydra base URL used (internal or public HTTPS)
}

// nativeHydraURL returns the Hydra public URL for native auth flows.
// If NativeOAuth.HydraPublicURL is configured (e.g. HTTPS public URL), it is used;
// otherwise falls back to the global HydraPublicURL (internal HTTP).
func (s *APIServer) nativeHydraURL() string {
	if s.config.NativeOAuth != nil && s.config.NativeOAuth.HydraPublicURL != "" {
		return strings.TrimSuffix(s.config.NativeOAuth.HydraPublicURL, "/")
	}
	return strings.TrimSuffix(s.config.HydraPublicURL, "/")
}

func (s *APIServer) initiateHydraNativeAuth(ctx context.Context, client *http.Client, clientID, redirectURI, scope, state, codeChallenge, hydraBaseURL string) (*hydraNativeAuthResult, error) {
	publicURL := strings.TrimSuffix(hydraBaseURL, "/")
	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("redirect_uri", redirectURI)
	params.Set("response_type", "code")
	params.Set("scope", scope)
	params.Set("state", state)
	params.Set("code_challenge", codeChallenge)
	params.Set("code_challenge_method", "S256")
	params.Set("prompt", "login")
	params.Set("access_type", "offline")

	log.Printf("[DEBUG] Initiating Hydra Auth: client_id=%s, redirect_uri=%s", clientID, redirectURI)

	authURL := fmt.Sprintf("%s/oauth2/auth?%s", publicURL, params.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, authURL, nil)
	if err != nil {
		return nil, err
	}
	// When using internal HTTP URL, simulate an external request so Hydra
	// uses consistent cookie handling. Not needed when hydraBaseURL is already
	// the public HTTPS endpoint (e.g. https://one-auth.h2os.cloud).
	if pu, err := url.Parse(publicURL); err == nil && pu.Scheme != "https" {
		if ru, err := url.Parse(redirectURI); err == nil && ru.Host != "" {
			req.Header.Set("X-Forwarded-Proto", ru.Scheme)
			req.Header.Set("X-Forwarded-Host", ru.Host)
			req.Host = ru.Host
		}
	}
	httpClient := client
	if httpClient == nil {
		httpClient = s.noRedirectClient
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected hydra auth status %d: %s", resp.StatusCode, string(body))
	}

	// Capture cookies (CSRF etc.) — these must be forwarded in subsequent
	// redirect-following requests, because the cookie jar's domain matching
	// may fail when Hydra sets cookies for ".h2os.cloud" but we request
	// "http://hydra:4444" internally.
	hydraCookies := resp.Cookies()
	for _, c := range hydraCookies {
		log.Printf("[DEBUG] Hydra auth cookie: name=%s domain=%s path=%s secure=%v value_len=%d", c.Name, c.Domain, c.Path, c.Secure, len(c.Value))
	}
	if len(hydraCookies) == 0 {
		log.Printf("[DEBUG] Hydra auth response has NO cookies. Set-Cookie headers: %v", resp.Header["Set-Cookie"])
	}

	location := resp.Header.Get("Location")
	if location == "" {
		return nil, fmt.Errorf("missing hydra login redirect")
	}
	val, err := extractQueryValue(location, "login_challenge")
	if err != nil {
		// 检查是否有错误信息
		if errVal, _ := extractQueryValue(location, "error"); errVal != "" {
			desc, _ := extractQueryValue(location, "error_description")
			return nil, fmt.Errorf("hydra returned error: %s (%s)", errVal, desc)
		}
		return nil, fmt.Errorf("%w. Location: %s", err, location)
	}
	result := &hydraNativeAuthResult{LoginChallenge: val, Cookies: hydraCookies, HydraBaseURL: hydraBaseURL}
	if ru, err := url.Parse(redirectURI); err == nil && ru.Host != "" {
		result.PublicHost = ru.Host
		result.PublicScheme = ru.Scheme
	}
	return result, nil
}

func (s *APIServer) acceptHydraLoginRequest(ctx context.Context, loginChallenge, subject string, rememberFor int, ctxData map[string]interface{}) (string, error) {
	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	endpoint := fmt.Sprintf("%s/admin/oauth2/auth/requests/login/accept?login_challenge=%s", admin, url.QueryEscape(loginChallenge))
	payload := map[string]interface{}{
		"subject":  subject,
		"context":  ctxData,
		"remember": rememberFor > 0,
	}
	if rememberFor > 0 {
		payload["remember_for"] = rememberFor
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.executeHydraAdminRequest(ctx, req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("hydra login accept failed: %s", string(b))
	}
	var data struct {
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	if data.RedirectTo == "" {
		return "", fmt.Errorf("hydra login response missing redirect_to")
	}
	return data.RedirectTo, nil
}

func (s *APIServer) acceptHydraConsentRequest(ctx context.Context, consentChallenge string, scopes []string, rememberFor int, sessionClaims map[string]interface{}) (string, error) {
	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	endpoint := fmt.Sprintf("%s/admin/oauth2/auth/requests/consent/accept?consent_challenge=%s", admin, url.QueryEscape(consentChallenge))

	payload := map[string]interface{}{
		"grant_scope":                 scopes,
		"grant_access_token_audience": []string{},
		"remember":                    rememberFor > 0,
	}
	if rememberFor > 0 {
		payload["remember_for"] = rememberFor
	}
	payload["session"] = map[string]interface{}{
		"access_token": cloneMap(sessionClaims),
		"id_token":     cloneMap(sessionClaims),
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.executeHydraAdminRequest(ctx, req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("hydra consent accept failed: %s", string(b))
	}
	var data struct {
		RedirectTo string `json:"redirect_to"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	if data.RedirectTo == "" {
		return "", fmt.Errorf("hydra consent response missing redirect_to")
	}
	return data.RedirectTo, nil
}

func (s *APIServer) newHydraBrowserClient() *http.Client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		log.Printf("⚠️  Failed to create cookie jar for Hydra browser client: %v", err)
		return s.noRedirectClient
	}
	return &http.Client{
		Timeout: 10 * time.Second,
		Jar:     jar,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func (s *APIServer) resolveHydraAuthRedirect(ctx context.Context, client *http.Client, initialURL string, hydraCookies []*http.Cookie, hydraBaseURL string, publicHost ...string) (string, error) {
	var pHost, pScheme string
	if len(publicHost) >= 1 {
		pHost = publicHost[0]
	}
	if len(publicHost) >= 2 {
		pScheme = publicHost[1]
	}
	if pScheme == "" {
		pScheme = "https"
	}
	if strings.TrimSpace(initialURL) == "" {
		return "", fmt.Errorf("hydra redirect url empty")
	}
	current, err := s.normalizeHydraAuthURL(initialURL, hydraBaseURL)
	if err != nil {
		return "", err
	}

	// Determine if the hydra base URL is already HTTPS (public endpoint).
	// If so, we don't need the X-Forwarded-* hack or _insecure cookie workaround.
	isHTTPS := strings.HasPrefix(strings.TrimSuffix(hydraBaseURL, "/"), "https://")

	httpClient := client
	if httpClient == nil {
		httpClient = s.noRedirectClient
	}
	for hop := 0; hop < hydraRedirectMaxHops; hop++ {
		normalized, err := s.normalizeHydraAuthURL(current, hydraBaseURL)
		if err != nil {
			return "", err
		}
		current = normalized
		parsed, err := url.Parse(current)
		if err != nil {
			return "", fmt.Errorf("invalid hydra redirect url: %w", err)
		}
		query := parsed.Query()
		if query.Get("code") != "" || query.Get("error") != "" || query.Get("consent_challenge") != "" {
			return current, nil
		}
		verifier := query.Get("login_verifier")
		if verifier == "" {
			verifier = query.Get("consent_verifier")
		}
		if verifier == "" {
			return current, nil
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, current, nil)
		if err != nil {
			return "", err
		}
		if !isHTTPS {
			// Simulate external request so Hydra's cookie handling matches the
			// initial /oauth2/auth request (same domain, same scheme).
			if pHost != "" {
				req.Header.Set("X-Forwarded-Proto", pScheme)
				req.Header.Set("X-Forwarded-Host", pHost)
				req.Host = pHost
			}
		}
		for _, c := range hydraCookies {
			req.AddCookie(c)
			if !isHTTPS {
				// Hydra uses different cookie names for HTTP vs HTTPS:
				//   HTTPS: ory_hydra_login_csrf_<hash>  (Secure=true)
				//   HTTP:  ory_hydra_login_csrf_<hash>_insecure
				// Since we're making an internal HTTP request, Hydra may look for
				// the _insecure variant even though we set X-Forwarded-Proto.
				// Send both variants to ensure CSRF validation succeeds.
				if c.Secure && !strings.HasSuffix(c.Name, "_insecure") {
					req.AddCookie(&http.Cookie{Name: c.Name + "_insecure", Value: c.Value})
				}
			}
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			return "", err
		}
		if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusSeeOther {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return "", fmt.Errorf("unexpected hydra redirect status %d: %s", resp.StatusCode, string(body))
		}
		next := resp.Header.Get("Location")
		resp.Body.Close()
		if next == "" {
			return "", fmt.Errorf("hydra redirect missing location header")
		}
		current = next
	}
	return "", fmt.Errorf("hydra redirect chain exceeded %d hops", hydraRedirectMaxHops)
}

func (s *APIServer) normalizeHydraAuthURL(raw string, hydraBaseURLOverride ...string) (string, error) {
	baseRaw := strings.TrimSuffix(s.config.HydraPublicURL, "/")
	if len(hydraBaseURLOverride) > 0 && hydraBaseURLOverride[0] != "" {
		baseRaw = strings.TrimSuffix(hydraBaseURLOverride[0], "/")
	}
	base, err := url.Parse(baseRaw)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return raw, nil
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}

	if !u.IsAbs() {
		u = base.ResolveReference(u)
	}

	query := u.Query()
	isHydraAuth := strings.HasPrefix(u.Path, "/oauth2/") ||
		query.Get("login_verifier") != "" ||
		query.Get("consent_verifier") != "" ||
		query.Get("consent_challenge") != ""

	if isHydraAuth && (u.Scheme != base.Scheme || u.Host != base.Host) {
		u.Scheme = base.Scheme
		u.Host = base.Host
	}

	return u.String(), nil
}

func (s *APIServer) exchangeHydraCodeForToken(ctx context.Context, clientID, code, codeVerifier, redirectURI string) (map[string]interface{}, error) {
	values := url.Values{}
	values.Set("grant_type", "authorization_code")
	values.Set("client_id", clientID)
	values.Set("code", code)
	values.Set("code_verifier", codeVerifier)
	values.Set("redirect_uri", redirectURI)

	public := strings.TrimSuffix(s.config.HydraPublicURL, "/")
	endpoint := fmt.Sprintf("%s/oauth2/token", public)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hydra token exchange failed: %s", string(body))
	}
	var payload map[string]interface{}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func (s *APIServer) introspectToken(ctx context.Context, token string) (map[string]interface{}, error) {
	admin := strings.TrimSuffix(s.config.HydraAdminURL, "/")
	endpoint := fmt.Sprintf("%s/admin/oauth2/introspect", admin)
	values := url.Values{}
	values.Set("token", token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.executeHydraAdminRequest(ctx, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("hydra introspection failed: %s", string(b))
	}
	var payload map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func (s *APIServer) executeHydraAdminRequest(ctx context.Context, req *http.Request) (*http.Response, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	req = req.WithContext(ctx)
	if err := s.attachHydraAdminAuth(ctx, req); err != nil {
		return nil, err
	}
	return s.httpClient.Do(req)
}

func (s *APIServer) attachHydraAdminAuth(ctx context.Context, req *http.Request) error {
	if s.hydraAdminAuth == nil {
		return nil
	}
	header, err := s.hydraAdminAuth.AuthorizationHeader(ctx)
	if err != nil {
		return err
	}
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	return nil
}

func extractCodeAndState(redirectURL string) (string, string, error) {
	parsed, err := url.Parse(redirectURL)
	if err != nil {
		return "", "", err
	}
	code := parsed.Query().Get("code")
	state := parsed.Query().Get("state")
	if code == "" {
		return "", "", fmt.Errorf("missing authorization code")
	}
	return code, state, nil
}

func extractQueryValue(rawURL, key string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	value := parsed.Query().Get(key)
	if value == "" {
		return "", fmt.Errorf("missing %s", key)
	}
	return value, nil
}

func extractBearerToken(header string) string {
	header = strings.TrimSpace(header)
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 {
		return ""
	}
	if !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func randomState() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

func computePKCEChallenge(verifier string) (string, error) {
	if verifier == "" {
		return "", fmt.Errorf("verifier empty")
	}
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func buildWeChatSubject(prefix, unionID, openID string) string {
	if unionID != "" {
		return fmt.Sprintf("%s:%s", prefix, unionID)
	}
	return fmt.Sprintf("%s:%s", prefix, openID)
}

func cloneMap(input map[string]interface{}) map[string]interface{} {
	if input == nil {
		return map[string]interface{}{}
	}
	out := make(map[string]interface{}, len(input))
	for k, v := range input {
		out[k] = v
	}
	return out
}

type miniProgramSession struct {
	OpenID     string
	UnionID    string
	SessionKey string
}

type wechatPhoneInfo struct {
	PhoneNumber     string
	PurePhoneNumber string
	CountryCode     string
	RawPhoneNumber  string
}

func (s *APIServer) getMiniProgramAccessToken(ctx context.Context) (string, error) {
	cfg := s.config.WeChatMini
	if cfg == nil || cfg.AppID == "" || cfg.AppSecret == "" {
		return "", fmt.Errorf("wechat mini config missing")
	}

	s.miniTokenMu.Lock()
	defer s.miniTokenMu.Unlock()

	if s.miniAccessToken != "" && time.Until(s.miniTokenExpiry) > time.Minute {
		return s.miniAccessToken, nil
	}

	tokenURL := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s",
		url.QueryEscape(cfg.AppID), url.QueryEscape(cfg.AppSecret))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var data struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	if data.ErrCode != 0 {
		return "", fmt.Errorf("wechat access_token error %d: %s", data.ErrCode, data.ErrMsg)
	}
	if data.AccessToken == "" {
		return "", fmt.Errorf("wechat access_token missing")
	}
	validFor := time.Duration(data.ExpiresIn) * time.Second
	if validFor <= 0 {
		validFor = time.Hour
	}
	expiry := time.Now().Add(validFor)
	if validFor > time.Minute {
		expiry = expiry.Add(-time.Minute)
	}
	s.miniAccessToken = data.AccessToken
	s.miniTokenExpiry = expiry
	return s.miniAccessToken, nil
}

func (s *APIServer) fetchMiniProgramPhoneNumber(ctx context.Context, phoneCode string) (*wechatPhoneInfo, error) {
	if strings.TrimSpace(phoneCode) == "" {
		return nil, fmt.Errorf("phone code empty")
	}
	accessToken, err := s.getMiniProgramAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	payload := map[string]string{"code": phoneCode}
	body, _ := json.Marshal(payload)
	endpoint := fmt.Sprintf("https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=%s", url.QueryEscape(accessToken))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data struct {
		ErrCode   int    `json:"errcode"`
		ErrMsg    string `json:"errmsg"`
		PhoneInfo struct {
			PhoneNumber     string `json:"phoneNumber"`
			PurePhoneNumber string `json:"purePhoneNumber"`
			CountryCode     string `json:"countryCode"`
		} `json:"phone_info"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if data.ErrCode != 0 {
		return nil, fmt.Errorf("wechat phone error %d: %s", data.ErrCode, data.ErrMsg)
	}
	normalized := normalizeWeChatPhoneNumber(data.PhoneInfo.PhoneNumber, data.PhoneInfo.CountryCode)
	if normalized == "" {
		return nil, fmt.Errorf("wechat phone missing in response")
	}
	return &wechatPhoneInfo{
		PhoneNumber:     normalized,
		PurePhoneNumber: data.PhoneInfo.PurePhoneNumber,
		CountryCode:     data.PhoneInfo.CountryCode,
		RawPhoneNumber:  data.PhoneInfo.PhoneNumber,
	}, nil
}

func normalizeWeChatPhoneNumber(phoneNumber, countryCode string) string {
	phone := strings.TrimSpace(phoneNumber)
	if phone == "" {
		return ""
	}
	// 微信返回的 countryCode 是数字区号如 "86"，转为 ISO 区域码后用 libphonenumber 解析
	region := kratos.DefaultPhoneRegion
	if cc := strings.TrimSpace(countryCode); cc != "" {
		if r := regionFromCountryCode(cc); r != "" {
			region = r
		}
	}
	return kratos.NormalizePhoneNumberWithRegion(phone, region)
}

// regionFromCountryCode 将数字区号(如 "86")转为 ISO 3166-1 alpha-2 区域码(如 "CN")
func regionFromCountryCode(cc string) string {
	// 常见区号映射，覆盖主要国家
	m := map[string]string{
		"86": "CN", "1": "US", "44": "GB", "81": "JP", "82": "KR",
		"91": "IN", "61": "AU", "49": "DE", "33": "FR", "7": "RU",
		"852": "HK", "853": "MO", "886": "TW", "65": "SG", "60": "MY",
	}
	if r, ok := m[cc]; ok {
		return r
	}
	return ""
}

type staticHydraAdminAuthorizer struct {
	header string
}

func (s *staticHydraAdminAuthorizer) AuthorizationHeader(ctx context.Context) (string, error) {
	return s.header, nil
}

type hydraClientCredentialsAuthorizer struct {
	cfg        *config.Config
	httpClient *http.Client
	mu         sync.Mutex
	token      string
	expiry     time.Time
}

func newHydraClientCredentialsAuthorizer(cfg *config.Config, httpClient *http.Client) hydraAdminAuthorizer {
	return &hydraClientCredentialsAuthorizer{
		cfg:        cfg,
		httpClient: httpClient,
	}
}

func (a *hydraClientCredentialsAuthorizer) AuthorizationHeader(ctx context.Context) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.token != "" && time.Until(a.expiry) > time.Minute {
		return a.token, nil
	}
	if err := a.refreshToken(ctx); err != nil {
		return "", err
	}
	return a.token, nil
}

func (a *hydraClientCredentialsAuthorizer) refreshToken(ctx context.Context) error {
	publicURL := strings.TrimSuffix(a.cfg.HydraPublicURL, "/")
	if publicURL == "" {
		return fmt.Errorf("hydra public url not configured")
	}
	scope := a.cfg.HydraAdminScope
	if scope == "" {
		scope = "hydra.admin"
	}
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", a.cfg.HydraAdminClientID)
	form.Set("client_secret", a.cfg.HydraAdminClientSecret)
	form.Set("scope", scope)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/oauth2/token", publicURL), strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := a.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("hydra admin token request failed: %s", string(b))
	}
	var data struct {
		AccessToken string `json:"access_token"`
		TokenType   string `json:"token_type"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return err
	}
	if data.AccessToken == "" {
		return fmt.Errorf("hydra admin token missing access_token")
	}
	tokenType := data.TokenType
	if tokenType == "" {
		tokenType = "Bearer"
	}
	a.token = fmt.Sprintf("%s %s", tokenType, data.AccessToken)
	lifetime := time.Duration(data.ExpiresIn) * time.Second
	if lifetime <= 0 {
		lifetime = time.Hour
	}
	a.expiry = time.Now().Add(lifetime - time.Minute)
	return nil
}

// authenticateWithKratos verifies username/password credentials via Kratos Login Flow.
func (s *APIServer) authenticateWithKratos(ctx context.Context, username, password string) (*kratosIdentity, error) {
	// 智能规范化：如果 identifier 像手机号，转为 E.164 格式
	if kratos.IsLikelyPhone(username) {
		normalized := kratos.NormalizePhoneNumber(username)
		log.Printf("📱 [authenticateWithKratos] 检测到手机号，规范化: %s -> %s", username, normalized)
		username = normalized
	}

	kratosPublic := strings.TrimSuffix(s.config.KratosPublicURL, "/")

	// 1. 创建 Native Login Flow
	flowURL := fmt.Sprintf("%s/self-service/login/api", kratosPublic)
	flowReq, err := http.NewRequestWithContext(ctx, http.MethodGet, flowURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create flow request failed: %w", err)
	}

	flowResp, err := s.httpClient.Do(flowReq)
	if err != nil {
		return nil, fmt.Errorf("create login flow failed: %w", err)
	}
	defer flowResp.Body.Close()

	if flowResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(flowResp.Body)
		return nil, fmt.Errorf("create login flow returned %d: %s", flowResp.StatusCode, string(body))
	}

	var flowData struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(flowResp.Body).Decode(&flowData); err != nil {
		return nil, fmt.Errorf("decode flow response failed: %w", err)
	}

	// 2. 提交密码凭证
	submitURL := fmt.Sprintf("%s/self-service/login?flow=%s", kratosPublic, flowData.ID)
	submitPayload := map[string]interface{}{
		"method":     "password",
		"identifier": username,
		"password":   password,
	}
	submitBody, _ := json.Marshal(submitPayload)

	submitReq, err := http.NewRequestWithContext(ctx, http.MethodPost, submitURL, bytes.NewReader(submitBody))
	if err != nil {
		return nil, fmt.Errorf("create submit request failed: %w", err)
	}
	submitReq.Header.Set("Content-Type", "application/json")
	submitReq.Header.Set("Accept", "application/json")

	log.Printf("[DEBUG][authenticateWithKratos] submitting to %s, identifier=%s, payload_len=%d", submitURL, username, len(submitBody))

	submitResp, err := s.httpClient.Do(submitReq)
	if err != nil {
		return nil, fmt.Errorf("submit password failed: %w", err)
	}
	defer submitResp.Body.Close()

	submitRespBody, _ := io.ReadAll(submitResp.Body)

	log.Printf("[DEBUG][authenticateWithKratos] Kratos response status=%d, body_len=%d", submitResp.StatusCode, len(submitRespBody))

	// 3. 检查响应状态
	if submitResp.StatusCode != http.StatusOK {
		// 如果是 400 且 identifier 是规范化后的手机号，用原始输入重试
		return nil, fmt.Errorf("authentication failed: %s", string(submitRespBody))
	}

	var loginResult struct {
		Session struct {
			Identity struct {
				ID     string                 `json:"id"`
				Traits map[string]interface{} `json:"traits"`
			} `json:"identity"`
		} `json:"session"`
	}
	if err := json.Unmarshal(submitRespBody, &loginResult); err != nil {
		return nil, fmt.Errorf("decode login result failed: %w", err)
	}

	if loginResult.Session.Identity.ID == "" {
		return nil, fmt.Errorf("login failed: no identity returned")
	}

	// 4. 返回用户身份信息
	identity := &kratosIdentity{
		ID:     loginResult.Session.Identity.ID,
		Traits: loginResult.Session.Identity.Traits,
	}

	return identity, nil
}

// kratosIdentity represents a Kratos identity.
type kratosIdentity struct {
	ID     string
	Traits map[string]interface{}
}

// handlePublicUIConfig returns the UI configuration for a specific client
// GET /api/public/ui-config?client_id=... or ?login_challenge=...
func (s *APIServer) handlePublicUIConfig(w http.ResponseWriter, r *http.Request) {
	clientID := r.URL.Query().Get("client_id")
	loginChallenge := r.URL.Query().Get("login_challenge")

	// If login_challenge is provided, try to resolve client_id from Hydra
	if clientID == "" && loginChallenge != "" {
		// Call Hydra Admin API to get login request details
		reqURL := fmt.Sprintf("%s/admin/oauth2/auth/requests/login?login_challenge=%s", s.config.HydraAdminURL, loginChallenge)
		req, err := http.NewRequest("GET", reqURL, nil)
		if err == nil {
			if s.hydraAdminAuth != nil {
				authHeader, _ := s.hydraAdminAuth.AuthorizationHeader(r.Context())
				if authHeader != "" {
					req.Header.Set("Authorization", authHeader)
				}
			}
			resp, err := s.httpClient.Do(req)
			if err == nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var loginRequest struct {
						Client struct {
							ClientID string `json:"client_id"`
						} `json:"client"`
					}
					if err := json.NewDecoder(resp.Body).Decode(&loginRequest); err == nil {
						clientID = loginRequest.Client.ClientID
						log.Printf("🔍 [UI Config] Resolved client_id=%s from login_challenge", clientID)
					}
				}
			} else {
				log.Printf("⚠️ [UI Config] Failed to fetch login request from Hydra: %v", err)
			}
		}
	}

	// Default config
	config := s.uiConfig["default"]

	// Override with client specific config if found
	if clientID != "" {
		if clientConfig, ok := s.uiConfig[clientID]; ok {
			// Merge logic: we simply overwrite for now, assuming full config or careful partials
			// For a more robust merge, we'd check field by field.
			// Here we assume the JSON structure is complete or the struct zeros are acceptable.
			// Let's copy significant fields from specific config.

			// Theme override
			if clientConfig.Theme != "" {
				config.Theme = clientConfig.Theme
			}

			// UI Appearance override
			if clientConfig.UI.Title != "" {
				config.UI.Title = clientConfig.UI.Title
			}
			if clientConfig.UI.LogoURL != "" {
				config.UI.LogoURL = clientConfig.UI.LogoURL
			}
			if clientConfig.UI.ThemeColor != "" {
				config.UI.ThemeColor = clientConfig.UI.ThemeColor
			}
			if clientConfig.UI.BackgroundImage != "" {
				config.UI.BackgroundImage = clientConfig.UI.BackgroundImage
			}

			// Features override (bools are tricky if false is meaningful, but here specific config usually defines preference)
			// A simple way is to use the specific config's features block entirely if it's "valid" (e.g. login_methods not empty)
			if len(clientConfig.Features.LoginMethods) > 0 {
				config.Features = clientConfig.Features
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60") // Cache for 1 minute
	json.NewEncoder(w).Encode(config)
}

// handleThemeCSS serves theme CSS files from config/themes directory
// GET /api/public/themes/{name}.css
func (s *APIServer) handleThemeCSS(w http.ResponseWriter, r *http.Request) {
	// Extract theme name from URL: /api/public/themes/{name}.css
	path := strings.TrimPrefix(r.URL.Path, "/api/public/themes/")

	// Security: only allow .css files and prevent directory traversal
	if !strings.HasSuffix(path, ".css") {
		http.Error(w, "Invalid file type", http.StatusBadRequest)
		return
	}

	// Extract theme name (remove .css suffix)
	themeName := strings.TrimSuffix(path, ".css")

	// Security: prevent directory traversal
	if strings.Contains(themeName, "/") || strings.Contains(themeName, "\\") || strings.Contains(themeName, "..") {
		http.Error(w, "Invalid theme name", http.StatusBadRequest)
		return
	}

	// Construct file path
	themePath := fmt.Sprintf("config/themes/%s.css", themeName)

	// Read theme file
	content, err := os.ReadFile(themePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Try to fallback to default.css
			if themeName != "default" {
				log.Printf("⚠️ [Theme] Theme '%s' not found, falling back to default", themeName)
				themePath = "config/themes/default.css"
				content, err = os.ReadFile(themePath)
				if err != nil {
					http.Error(w, "Theme not found", http.StatusNotFound)
					return
				}
			} else {
				http.Error(w, "Theme not found", http.StatusNotFound)
				return
			}
		} else {
			log.Printf("❌ [Theme] Error reading theme file: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}

	// Also prepend base.css if it exists
	basePath := "config/themes/base.css"
	if baseContent, err := os.ReadFile(basePath); err == nil {
		// Prepend base.css content before theme content
		separator := []byte("\n\n/* ========== Theme: " + themeName + " ========== */\n\n")
		finalContent := make([]byte, 0, len(baseContent)+len(separator)+len(content))
		finalContent = append(finalContent, baseContent...)
		finalContent = append(finalContent, separator...)
		finalContent = append(finalContent, content...)
		content = finalContent
	}

	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600") // Cache for 1 hour
	w.Write(content)
	log.Printf("🎨 [Theme] Served theme: %s", themeName)
}
