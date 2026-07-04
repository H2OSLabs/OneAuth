package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"one-auth/internal/kratos"
)

// ImportConfig 导入配置
type ImportConfig struct {
	Input           string
	KratosAdminURL  string
	Workers         int
	DryRun          bool
	SkipExisting    bool   // 跳过已存在的用户
	ErrorFile       string // 错误记录文件
	ProgressFile    string // 进度文件（已处理的行号）
	Resume          bool   // 断点续传
}

// ImportResult 导入结果
type ImportResult struct {
	LineNumber int
	User       KeycloakUser
	Success    bool
	Error      string
	KratosID   string
}

func runImport() {
	cfg := &ImportConfig{}
	fs := flag.NewFlagSet("import", flag.ExitOnError)

	// 支持从环境变量读取默认值
	fs.StringVar(&cfg.Input, "input", getEnv("IMPORT_INPUT", ""), "JSONL 输入文件路径 (必填)")
	fs.StringVar(&cfg.KratosAdminURL, "kratos-admin", getEnv("KRATOS_ADMIN_URL", "http://localhost:4434"), "Kratos Admin API URL")
	fs.IntVar(&cfg.Workers, "workers", getEnvInt("IMPORT_WORKERS", 5), "并发 worker 数量")
	fs.BoolVar(&cfg.DryRun, "dry-run", true, "试运行模式（不实际创建用户）")
	fs.BoolVar(&cfg.SkipExisting, "skip-existing", true, "跳过已存在的用户")
	fs.StringVar(&cfg.ErrorFile, "error-file", "", "错误记录文件 (默认: {input}.errors.jsonl)")
	fs.StringVar(&cfg.ProgressFile, "progress-file", "", "进度文件 (默认: {input}.progress)")
	fs.BoolVar(&cfg.Resume, "resume", true, "从断点续传")

	fs.Usage = func() {
		fmt.Println(`从 JSONL 文件导入用户到 Kratos

用法:
  keycloak-migrate import [options]

选项:`)
		fs.PrintDefaults()
		fmt.Println(`
示例:
  # 试运行（检查数据但不创建用户）
  keycloak-migrate import \
    --input users.jsonl \
    --kratos-admin http://localhost:4434 \
    --dry-run=true

  # 正式导入（5 个并发）
  keycloak-migrate import \
    --input users.jsonl \
    --kratos-admin http://localhost:4434 \
    --workers 5 \
    --dry-run=false

  # 断点续传
  keycloak-migrate import \
    --input users.jsonl \
    --kratos-admin http://localhost:4434 \
    --resume=true \
    --dry-run=false`)
	}

	if err := fs.Parse(os.Args[1:]); err != nil {
		log.Fatal(err)
	}

	// 验证必填参数
	if cfg.Input == "" {
		log.Fatal("❌ --input 是必填参数")
	}

	// 设置默认文件路径
	if cfg.ErrorFile == "" {
		cfg.ErrorFile = cfg.Input + ".errors.jsonl"
	}
	if cfg.ProgressFile == "" {
		cfg.ProgressFile = cfg.Input + ".progress"
	}

	if err := doImport(cfg); err != nil {
		log.Fatalf("❌ 导入失败: %v", err)
	}
}

func doImport(cfg *ImportConfig) error {
	// 打开输入文件
	file, err := os.Open(cfg.Input)
	if err != nil {
		return fmt.Errorf("打开输入文件失败: %w", err)
	}
	defer file.Close()

	// 统计总行数
	totalLines, err := countLines(cfg.Input)
	if err != nil {
		log.Printf("⚠️ 无法统计文件行数: %v", err)
		totalLines = -1
	} else {
		log.Printf("📊 输入文件共 %d 行", totalLines)
	}

	// 检查断点
	startLine := 0
	if cfg.Resume {
		if line, err := readOffset(cfg.ProgressFile); err == nil && line > 0 {
			startLine = line
			log.Printf("📍 从断点续传: line=%d", startLine)
		}
	}

	// 打开错误文件
	errorFile, err := os.OpenFile(cfg.ErrorFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("打开错误文件失败: %w", err)
	}
	defer errorFile.Close()
	errorWriter := bufio.NewWriter(errorFile)
	defer errorWriter.Flush()

	// 创建 Kratos 客户端
	kratosClient := kratos.NewClient(cfg.KratosAdminURL, "")

	// 创建 worker pool
	userChan := make(chan struct {
		lineNum int
		user    KeycloakUser
	}, cfg.Workers*2)
	resultChan := make(chan ImportResult, cfg.Workers*2)

	var wg sync.WaitGroup
	ctx := context.Background()

	// 启动 workers
	for i := 0; i < cfg.Workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for item := range userChan {
				result := processUser(ctx, kratosClient, item.user, item.lineNum, cfg.DryRun, cfg.SkipExisting)
				resultChan <- result
			}
		}(i)
	}

	// 统计变量
	var (
		processed  int64
		succeeded  int64
		skipped    int64
		failed     int64
		lastLine   int
	)

	// 结果处理 goroutine
	var resultWg sync.WaitGroup
	resultWg.Add(1)
	go func() {
		defer resultWg.Done()
		for result := range resultChan {
			atomic.AddInt64(&processed, 1)
			if result.Success {
				if result.Error == "skipped" {
					atomic.AddInt64(&skipped, 1)
				} else {
					atomic.AddInt64(&succeeded, 1)
				}
			} else {
				atomic.AddInt64(&failed, 1)
				// 写入错误文件
				errRecord := map[string]interface{}{
					"line":     result.LineNumber,
					"user_id":  result.User.ID,
					"username": result.User.Username,
					"email":    result.User.Email,
					"error":    result.Error,
				}
				errLine, _ := json.Marshal(errRecord)
				errorWriter.Write(errLine)
				errorWriter.WriteString("\n")
			}
			lastLine = result.LineNumber
		}
	}()

	// 进度显示 goroutine
	startTime := time.Now()
	ticker := time.NewTicker(2 * time.Second)
	stopProgress := make(chan struct{})
	go func() {
		for {
			select {
			case <-ticker.C:
				p := atomic.LoadInt64(&processed)
				s := atomic.LoadInt64(&succeeded)
				sk := atomic.LoadInt64(&skipped)
				f := atomic.LoadInt64(&failed)
				elapsed := time.Since(startTime)
				speed := float64(p) / elapsed.Seconds()

				if totalLines > 0 && p > 0 {
					remaining := totalLines - int(p) - startLine
					eta := time.Duration(float64(remaining)/speed) * time.Second
					progress := float64(int(p)+startLine) / float64(totalLines) * 100
					log.Printf("📦 进度: %d/%d (%.1f%%) | ✅ %d | ⏭️ %d | ❌ %d | 速度: %.1f/s | ETA: %v",
						int(p)+startLine, totalLines, progress, s, sk, f, speed, eta.Round(time.Second))
				} else {
					log.Printf("📦 已处理: %d | ✅ %d | ⏭️ %d | ❌ %d | 速度: %.1f/s",
						p, s, sk, f, speed)
				}

				// 保存进度
				writeOffset(cfg.ProgressFile, lastLine)
				errorWriter.Flush()
			case <-stopProgress:
				ticker.Stop()
				return
			}
		}
	}()

	// 读取并分发用户
	scanner := bufio.NewScanner(file)
	// 增加缓冲区大小以处理大行
	buf := make([]byte, 0, 1024*1024)
	scanner.Buffer(buf, 10*1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++

		// 跳过已处理的行
		if lineNum <= startLine {
			continue
		}

		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var user KeycloakUser
		if err := json.Unmarshal([]byte(line), &user); err != nil {
			resultChan <- ImportResult{
				LineNumber: lineNum,
				User:       KeycloakUser{},
				Success:    false,
				Error:      fmt.Sprintf("JSON 解析失败: %v", err),
			}
			continue
		}

		userChan <- struct {
			lineNum int
			user    KeycloakUser
		}{lineNum, user}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("⚠️ 读取文件时出错: %v", err)
	}

	// 关闭通道，等待完成
	close(userChan)
	wg.Wait()
	close(resultChan)
	resultWg.Wait()
	close(stopProgress)

	// 最终统计
	elapsed := time.Since(startTime)
	log.Println()
	log.Println("=" + strings.Repeat("=", 50))
	log.Println("📊 导入完成统计")
	log.Println("=" + strings.Repeat("=", 50))
	log.Printf("   ✅ 成功: %d", succeeded)
	log.Printf("   ⏭️  跳过: %d", skipped)
	log.Printf("   ❌ 失败: %d", failed)
	log.Printf("   📊 总计: %d", processed)
	log.Printf("   ⏱️  耗时: %v", elapsed.Round(time.Second))
	if processed > 0 {
		log.Printf("   🚀 速度: %.1f 用户/秒", float64(processed)/elapsed.Seconds())
	}

	if cfg.DryRun {
		log.Println()
		log.Println("⚠️  这是试运行模式，未实际创建用户")
		log.Println("   使用 --dry-run=false 进行正式导入")
	}

	if failed > 0 {
		log.Printf("\n⚠️  有 %d 个用户导入失败，详见: %s", failed, cfg.ErrorFile)
	}

	// 清理进度文件（如果全部完成）
	if startLine+int(processed) >= totalLines && totalLines > 0 {
		os.Remove(cfg.ProgressFile)
		log.Println("✅ 所有用户已处理完成")
	}

	return nil
}

// processUser 处理单个用户导入
func processUser(ctx context.Context, client *kratos.Client, user KeycloakUser, lineNum int, dryRun bool, skipExisting bool) ImportResult {
	result := ImportResult{
		LineNumber: lineNum,
		User:       user,
	}

	// 跳过禁用的用户
	if !user.Enabled {
		result.Success = true
		result.Error = "skipped"
		return result
	}

	// 构建 Kratos identity
	identityReq, err := buildKratosIdentity(user)
	if err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("构建 identity 失败: %v", err)
		return result
	}

	if dryRun {
		result.Success = true
		result.KratosID = "[dry-run]"
		return result
	}

	// 检查用户是否已存在
	if skipExisting {
		exists, existingID := checkUserExists(ctx, client, user)
		if exists {
			result.Success = true
			result.Error = "skipped"
			result.KratosID = existingID
			return result
		}
	}

	// 创建 identity
	identity, err := client.CreateIdentity(ctx, identityReq)
	if err != nil {
		// 如果是冲突错误（用户已存在），视为成功
		if strings.Contains(err.Error(), "conflict") || strings.Contains(err.Error(), "already exists") {
			result.Success = true
			result.Error = "skipped"
			return result
		}
		result.Success = false
		result.Error = fmt.Sprintf("创建 identity 失败: %v", err)
		return result
	}

	result.Success = true
	result.KratosID = identity.ID
	return result
}

// checkUserExists 检查用户是否已存在
func checkUserExists(ctx context.Context, client *kratos.Client, user KeycloakUser) (bool, string) {
	// 优先通过 phone 查找
	phone := extractPhone(user)
	if phone != "" {
		identity, err := client.FindIdentityByPhone(ctx, phone)
		if err == nil && identity != nil {
			return true, identity.ID
		}
	}

	// 通过 email 查找
	if user.Email != "" {
		identities, err := client.ListIdentities(ctx, &kratos.ListIdentitiesParams{
			CredentialsIdentifier: user.Email,
			PerPage:               1,
		})
		if err == nil && len(identities) > 0 {
			return true, identities[0].ID
		}
	}

	return false, ""
}

// buildKratosIdentity 从 Keycloak 用户构建 Kratos identity
func buildKratosIdentity(user KeycloakUser) (*kratos.CreateIdentityRequest, error) {
	traits := map[string]interface{}{}

	// 提取 phone
	phone := extractPhone(user)
	if phone != "" {
		traits["phone"] = kratos.NormalizePhoneNumber(phone)
	}

	// email
	if user.Email != "" {
		traits["email"] = user.Email
	}

	// WeChat unionid
	if user.Attributes != nil {
		if v, ok := user.Attributes["wxUnionid"]; ok && len(v) > 0 && v[0] != "" {
			traits["wechat"] = map[string]interface{}{
				"sub": v[0],
			}
		}
	}

	// name
	name := map[string]string{}
	if user.FirstName != "" {
		name["first"] = user.FirstName
	}
	if user.LastName != "" {
		name["last"] = user.LastName
	}
	if len(name) > 0 {
		traits["name"] = name
	}

	// 必须至少有一个标识符
	if traits["phone"] == nil && traits["email"] == nil && traits["wechat"] == nil {
		return nil, fmt.Errorf("没有可用的标识符 (email/phone/wechat)")
	}

	return &kratos.CreateIdentityRequest{
		SchemaID: "default",
		Traits:   traits,
		State:    "active",
	}, nil
}

// extractPhone 从 Keycloak 用户提取 phone
func extractPhone(user KeycloakUser) string {
	if user.Attributes == nil {
		return ""
	}

	// 尝试不同的属性名
	for _, key := range []string{"phone_number", "phoneNumber", "phone"} {
		if phones, ok := user.Attributes[key]; ok && len(phones) > 0 && phones[0] != "" {
			return phones[0]
		}
	}

	return ""
}

// countLines 统计文件行数
func countLines(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	count := 0
	for scanner.Scan() {
		count++
	}
	return count, scanner.Err()
}
