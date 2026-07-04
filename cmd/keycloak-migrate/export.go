package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// KeycloakUser Keycloak 用户结构
type KeycloakUser struct {
	ID                         string              `json:"id"`
	Username                   string              `json:"username"`
	Email                      string              `json:"email,omitempty"`
	EmailVerified              bool                `json:"emailVerified"`
	Enabled                    bool                `json:"enabled"`
	FirstName                  string              `json:"firstName,omitempty"`
	LastName                   string              `json:"lastName,omitempty"`
	Attributes                 map[string][]string `json:"attributes,omitempty"`
	CreatedTimestamp           int64               `json:"createdTimestamp,omitempty"`
	Totp                       bool                `json:"totp,omitempty"`
	DisableableCredentialTypes []string            `json:"disableableCredentialTypes,omitempty"`
	RequiredActions            []string            `json:"requiredActions,omitempty"`
	NotBefore                  int                 `json:"notBefore,omitempty"`
	Access                     map[string]bool     `json:"access,omitempty"`
}

// ExportConfig 导出配置
type ExportConfig struct {
	KeycloakURL  string
	Realm        string
	ClientID     string
	ClientSecret string
	Token        string // 直接提供的 token
	Output       string
	BatchSize    int
	Resume       bool // 是否从断点续传
}

func runExport() {
	cfg := &ExportConfig{}
	fs := flag.NewFlagSet("export", flag.ExitOnError)

	// 支持从环境变量读取默认值
	fs.StringVar(&cfg.KeycloakURL, "keycloak-url", getEnv("KEYCLOAK_URL", ""), "Keycloak 基础 URL (必填)")
	fs.StringVar(&cfg.Realm, "realm", getEnv("KEYCLOAK_REALM", ""), "Keycloak Realm 名称 (必填)")
	fs.StringVar(&cfg.ClientID, "client-id", getEnv("KEYCLOAK_CLIENT_ID", ""), "Admin Client ID")
	fs.StringVar(&cfg.ClientSecret, "client-secret", getEnv("KEYCLOAK_CLIENT_SECRET", ""), "Admin Client Secret")
	fs.StringVar(&cfg.Token, "token", getEnv("KEYCLOAK_TOKEN", ""), "直接提供 Admin Token (可选，优先于 client-id/secret)")
	fs.StringVar(&cfg.Output, "output", getEnv("EXPORT_OUTPUT", ""), "输出文件路径 (默认: keycloak-{realm}-users.jsonl)")
	fs.IntVar(&cfg.BatchSize, "batch-size", getEnvInt("EXPORT_BATCH_SIZE", 100), "每批获取的用户数量")
	fs.BoolVar(&cfg.Resume, "resume", true, "从断点续传")

	fs.Usage = func() {
		fmt.Println(`从 Keycloak 分页导出用户到 JSONL 文件

用法:
  keycloak-migrate export [options]

选项:`)
		fs.PrintDefaults()
		fmt.Println(`
示例:
  # 使用 client credentials 导出
  keycloak-migrate export \
    --keycloak-url https://auth.example.com \
    --realm my-realm \
    --client-id admin-client \
    --client-secret xxx \
    --output users.jsonl

  # 使用已有 token 导出
  keycloak-migrate export \
    --keycloak-url https://auth.example.com \
    --realm my-realm \
    --token "eyJhbG..." \
    --output users.jsonl

  # 断点续传（默认开启）
  keycloak-migrate export \
    --keycloak-url https://auth.example.com \
    --realm my-realm \
    --client-id admin-client \
    --client-secret xxx \
    --resume=true`)
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		log.Fatal(err)
	}

	// 验证必填参数
	if cfg.KeycloakURL == "" {
		log.Fatal("❌ --keycloak-url 是必填参数")
	}
	if cfg.Realm == "" {
		log.Fatal("❌ --realm 是必填参数")
	}
	if cfg.Token == "" && (cfg.ClientID == "" || cfg.ClientSecret == "") {
		log.Fatal("❌ 需要提供 --token 或者 --client-id 和 --client-secret")
	}

	// 设置默认输出文件
	if cfg.Output == "" {
		cfg.Output = fmt.Sprintf("keycloak-%s-users.jsonl", cfg.Realm)
	}

	if err := doExport(cfg); err != nil {
		log.Fatalf("❌ 导出失败: %v", err)
	}
}

func doExport(cfg *ExportConfig) error {
	// 获取 token
	token := cfg.Token
	if token == "" {
		var err error
		token, err = getKeycloakToken(cfg.KeycloakURL, cfg.Realm, cfg.ClientID, cfg.ClientSecret)
		if err != nil {
			return fmt.Errorf("获取 token 失败: %w", err)
		}
		log.Println("✅ 已通过 client credentials 获取 token")
	}

	// 获取用户总数
	totalUsers, err := getKeycloakUserCount(cfg.KeycloakURL, cfg.Realm, token)
	if err != nil {
		log.Printf("⚠️ 无法获取用户总数: %v (将继续导出)", err)
		totalUsers = -1
	} else {
		log.Printf("📊 Realm [%s] 共有 %d 个用户", cfg.Realm, totalUsers)
	}

	// 检查断点
	offsetFile := cfg.Output + ".offset"
	startOffset := 0
	if cfg.Resume {
		if offset, err := readOffset(offsetFile); err == nil && offset > 0 {
			startOffset = offset
			log.Printf("📍 从断点续传: offset=%d", startOffset)
		}
	}

	// 打开输出文件（追加模式）
	var file *os.File
	if startOffset > 0 {
		var err error
		file, err = os.OpenFile(cfg.Output, os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("打开输出文件失败: %w", err)
		}
	} else {
		var err error
		file, err = os.Create(cfg.Output)
		if err != nil {
			return fmt.Errorf("创建输出文件失败: %w", err)
		}
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	client := &http.Client{Timeout: 60 * time.Second}
	exported := 0
	offset := startOffset
	retryCount := 0
	maxRetries := 3

	log.Printf("🚀 开始导出用户 (batch_size=%d)...", cfg.BatchSize)
	startTime := time.Now()

	for {
		url := fmt.Sprintf("%s/admin/realms/%s/users?first=%d&max=%d",
			cfg.KeycloakURL, cfg.Realm, offset, cfg.BatchSize)

		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return fmt.Errorf("创建请求失败: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			retryCount++
			if retryCount > maxRetries {
				return fmt.Errorf("请求失败 (已重试 %d 次): %w", maxRetries, err)
			}
			log.Printf("⚠️ 请求失败，重试 %d/%d: %v", retryCount, maxRetries, err)
			time.Sleep(time.Duration(retryCount) * time.Second)
			continue
		}

		if resp.StatusCode == http.StatusUnauthorized {
			resp.Body.Close()
			// Token 过期，重新获取
			if cfg.ClientID != "" && cfg.ClientSecret != "" {
				log.Println("🔄 Token 过期，重新获取...")
				token, err = getKeycloakToken(cfg.KeycloakURL, cfg.Realm, cfg.ClientID, cfg.ClientSecret)
				if err != nil {
					return fmt.Errorf("重新获取 token 失败: %w", err)
				}
				continue
			}
			return fmt.Errorf("Token 无效或已过期")
		}

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			return fmt.Errorf("API 错误 (status=%d): %s", resp.StatusCode, string(body))
		}

		var users []KeycloakUser
		if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
			resp.Body.Close()
			retryCount++
			if retryCount > maxRetries {
				return fmt.Errorf("解析响应失败 (已重试 %d 次): %w", maxRetries, err)
			}
			log.Printf("⚠️ 解析失败，重试 %d/%d: %v", retryCount, maxRetries, err)
			time.Sleep(time.Duration(retryCount) * time.Second)
			continue
		}
		resp.Body.Close()

		// 重置重试计数
		retryCount = 0

		// 没有更多用户了
		if len(users) == 0 {
			break
		}

		// 写入 JSONL
		for _, user := range users {
			line, err := json.Marshal(user)
			if err != nil {
				log.Printf("⚠️ 序列化用户失败 (id=%s): %v", user.ID, err)
				continue
			}
			writer.Write(line)
			writer.WriteString("\n")
			exported++
		}

		// 刷新缓冲区
		writer.Flush()

		// 更新 offset
		offset += len(users)
		if err := writeOffset(offsetFile, offset); err != nil {
			log.Printf("⚠️ 保存断点失败: %v", err)
		}

		// 显示进度
		if totalUsers > 0 {
			progress := float64(offset) / float64(totalUsers) * 100
			elapsed := time.Since(startTime)
			speed := float64(exported) / elapsed.Seconds()
			eta := time.Duration(float64(totalUsers-offset)/speed) * time.Second
			log.Printf("📦 进度: %d/%d (%.1f%%) | 速度: %.1f/s | 预计剩余: %v",
				offset, totalUsers, progress, speed, eta.Round(time.Second))
		} else {
			log.Printf("📦 已导出: %d 个用户 (offset=%d)", exported, offset)
		}

		// 如果返回的用户数少于 batch size，说明已经到达末尾
		if len(users) < cfg.BatchSize {
			break
		}
	}

	// 导出完成，删除断点文件
	os.Remove(offsetFile)

	elapsed := time.Since(startTime)
	log.Printf("✅ 导出完成!")
	log.Printf("   📁 输出文件: %s", cfg.Output)
	log.Printf("   👥 导出用户: %d", exported)
	log.Printf("   ⏱️  耗时: %v", elapsed.Round(time.Second))

	return nil
}

// getKeycloakToken 通过 client credentials 获取 token
func getKeycloakToken(baseURL, realm, clientID, clientSecret string) (string, error) {
	tokenURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", baseURL, realm)

	body := strings.NewReader(fmt.Sprintf(
		"grant_type=client_credentials&client_id=%s&client_secret=%s",
		clientID, clientSecret))

	resp, err := http.Post(tokenURL, "application/x-www-form-urlencoded", body)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("获取 token 失败 (status=%d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("解析 token 响应失败: %w", err)
	}

	if result.AccessToken == "" {
		return "", fmt.Errorf("响应中没有 access_token")
	}

	return result.AccessToken, nil
}

// getKeycloakUserCount 获取用户总数
func getKeycloakUserCount(baseURL, realm, token string) (int, error) {
	url := fmt.Sprintf("%s/admin/realms/%s/users/count", baseURL, realm)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("获取用户数失败 (status=%d)", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	count, err := strconv.Atoi(strings.TrimSpace(string(bodyBytes)))
	if err != nil {
		return 0, fmt.Errorf("解析用户数失败: %w", err)
	}

	return count, nil
}

// readOffset 读取断点 offset
func readOffset(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

// writeOffset 写入断点 offset
func writeOffset(path string, offset int) error {
	return os.WriteFile(path, []byte(strconv.Itoa(offset)), 0644)
}
