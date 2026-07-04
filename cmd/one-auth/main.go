package main

import (
	"context"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"one-auth/internal/config"
	"one-auth/internal/lockout"
	"one-auth/internal/server"

	_ "one-auth/internal/oidc/adapters/wechat" // side-effect: register WeChat adapter
)

//go:embed embed/dist
var webDist embed.FS

func main() {
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Println("🚀 Starting OneAuth Service")
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// Load environment variables from .env files
	// .env.local takes precedence over .env (loaded first), but system env vars take precedence over both.
	if err := godotenv.Load(".env.local"); err == nil {
		log.Println("✅ Loaded .env.local")
	}
	if err := godotenv.Load(); err == nil {
		log.Println("✅ Loaded .env")
	}

	// 加载配置
	cfg := config.Load()
	log.Println("✅ Configuration loaded")

	// 验证配置
	if err := cfg.Validate(); err != nil {
		log.Fatalf("❌ Configuration validation failed: %v", err)
	}
	log.Println("✅ Configuration validated")

	// 准备嵌入的 Web 文件系统
	var distFS fs.FS
	var err error
	if webDist != (embed.FS{}) {
		distFS, err = fs.Sub(webDist, "embed/dist")
		if err != nil {
			log.Printf("⚠️  Warning: Failed to load embedded web files: %v", err)
			distFS = nil
		} else {
			log.Println("✅ Embedded web files loaded")
		}
	}

	// 创建共享的账号锁定管理器
	lockoutMgr := lockout.NewManager(cfg.AccountLockoutThreshold, cfg.AccountLockoutDuration)

	// 创建并启动 API 服务器（SMS + 扩展功能）
	apiServer := server.NewAPIServer(cfg, lockoutMgr)
	go func() {
		log.Printf("📡 API Server starting on %s", cfg.APIAddr)
		if err := apiServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ API Server failed: %v", err)
		}
	}()

	// 创建并启动 Web 服务器（静态文件）
	webServer := server.NewWebServer(cfg, distFS, server.WithLockoutManager(lockoutMgr))
	go func() {
		log.Printf("🌐 Web Server starting on %s", cfg.WebAddr)
		if err := webServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Web Server failed: %v", err)
		}
	}()

	// 等待服务启动
	time.Sleep(500 * time.Millisecond)

	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Println("✅ All services started successfully!")
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Printf("🌐 Web UI:     http://localhost%s", cfg.WebAddr)
	log.Printf("📡 API:        http://localhost%s", cfg.APIAddr)
	log.Printf("🔐 Kratos:     %s", cfg.KratosPublicURL)
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Println("💡 Press Ctrl+C to stop")
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// 优雅关闭
	gracefulShutdown(apiServer, webServer)
}

// gracefulShutdown 优雅关闭服务器
func gracefulShutdown(servers ...*http.Server) {
	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("\n━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Println("🛑 Shutting down servers...")
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭所有服务器
	for i, server := range servers {
		log.Printf("🔄 Shutting down server %d...", i+1)
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("❌ Server %d shutdown error: %v", i+1, err)
		} else {
			log.Printf("✅ Server %d stopped", i+1)
		}
	}

	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Println("✅ All servers stopped gracefully")
	log.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}
