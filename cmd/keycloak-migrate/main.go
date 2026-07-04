package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const version = "1.0.0"

func main() {
	// 加载同目录下的 .env 文件
	loadEnvFile()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	// 移除第一个参数，让子命令可以正常解析 flags
	os.Args = append([]string{os.Args[0]}, os.Args[2:]...)

	switch cmd {
	case "export":
		runExport()
	case "import":
		runImport()
	case "version", "-v", "--version":
		fmt.Printf("keycloak-migrate version %s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`keycloak-migrate - Keycloak to Kratos 用户迁移工具

用法:
  keycloak-migrate <command> [options]

命令:
  export    从 Keycloak 分页导出用户到 JSONL 文件
  import    从 JSONL 文件导入用户到 Kratos
  version   显示版本信息
  help      显示帮助信息

示例:
  # 导出用户（分页，支持断点续传）
  keycloak-migrate export \
    --keycloak-url https://auth.example.com \
    --realm my-realm \
    --client-id admin-client \
    --client-secret xxx \
    --output users.jsonl

  # 导入用户（并发，支持幂等）
  keycloak-migrate import \
    --input users.jsonl \
    --kratos-admin http://localhost:4434 \
    --workers 5

运行 'keycloak-migrate <command> --help' 获取命令详细帮助。

环境变量:
  支持从同目录下的 .env 文件加载配置，参见 .env.example`)
}

// loadEnvFile 加载同目录下的 .env 文件
func loadEnvFile() {
	// 获取可执行文件所在目录
	execPath, err := os.Executable()
	if err != nil {
		return
	}
	execDir := filepath.Dir(execPath)

	// 尝试加载 .env 文件
	envPaths := []string{
		filepath.Join(execDir, ".env"),
		".env", // 当前工作目录
	}

	for _, envPath := range envPaths {
		if err := loadEnvFromFile(envPath); err == nil {
			log.Printf("📁 已加载环境变量: %s", envPath)
			return
		}
	}
}

// loadEnvFromFile 从文件加载环境变量
func loadEnvFromFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 跳过空行和注释
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 解析 KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// 移除引号
		value = strings.Trim(value, `"'`)

		// 只设置未定义的环境变量（命令行参数优先）
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt 获取环境变量并转为 int，如果不存在或无效则返回默认值
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
