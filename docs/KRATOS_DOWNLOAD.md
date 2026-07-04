# Ory Kratos 可执行文件下载指南

## 📥 下载地址

**官方 GitHub Releases**: https://github.com/ory/kratos/releases

## 🪟 Windows 用户

### 方式一：直接下载（推荐）

1. 访问 https://github.com/ory/kratos/releases/latest
2. 找到 Assets 部分，下载：
   - `kratos_xxx_windows_amd64.zip` (64位)
   - 或 `kratos_xxx_windows_386.zip` (32位)
3. 解压到项目 `bin/` 目录
4. 重命名为 `kratos.exe`

```powershell
# 示例（v1.1.0）
Invoke-WebRequest -Uri "https://github.com/ory/kratos/releases/download/v1.1.0/kratos_1.1.0_windows_amd64.zip" -OutFile "kratos.zip"
Expand-Archive kratos.zip -DestinationPath bin/
Rename-Item bin/kratos_1.1.0_windows_amd64.exe bin/kratos.exe
Remove-Item kratos.zip
```

### 方式二：使用 Chocolatey

```powershell
# 安装 Chocolatey (如果未安装)
Set-ExecutionPolicy Bypass -Scope Process -Force
[System.Net.ServicePointManager]::SecurityProtocol = [System.Net.ServicePointManager]::SecurityProtocol -bor 3072
iex ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1'))

# 安装 Kratos
choco install ory-kratos -y

# 验证
kratos version
```

### 方式三：使用 Scoop

```powershell
# 安装 Scoop (如果未安装)
irm get.scoop.sh | iex

# 添加 extras bucket
scoop bucket add extras

# 安装 Kratos
scoop install kratos

# 验证
kratos version
```

## 🐧 Linux 用户

### 方式一：直接下载

```bash
# 下载（替换版本号）
VERSION="v1.1.0"
curl -LO "https://github.com/ory/kratos/releases/download/${VERSION}/kratos_${VERSION#v}_linux_amd64.tar.gz"

# 解压
tar -xzf "kratos_${VERSION#v}_linux_amd64.tar.gz"

# 移动到 bin 目录
mkdir -p bin
mv kratos bin/

# 添加执行权限
chmod +x bin/kratos

# 验证
./bin/kratos version
```

### 方式二：使用包管理器

**Debian/Ubuntu (APT)**

```bash
# 添加 Ory 源
sudo apt-key adv --keyserver keyserver.ubuntu.com --recv-keys 3A5C1C8F
echo "deb https://apt.ory.sh/ stable main" | sudo tee /etc/apt/sources.list.d/ory.list

# 安装
sudo apt update
sudo apt install ory-kratos -y
```

**Red Hat/CentOS (YUM)**

```bash
# 添加 Ory 源
cat <<EOF | sudo tee /etc/yum.repos.d/ory.repo
[ory]
name=ORY
baseurl=https://yum.ory.sh/stable/
enabled=1
gpgcheck=0
EOF

# 安装
sudo yum install ory-kratos -y
```

## 🍎 macOS 用户

### 方式一：使用 Homebrew（推荐）

```bash
# 安装 Homebrew (如果未安装)
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# 添加 Ory tap
brew tap ory/tap

# 安装 Kratos
brew install ory/tap/kratos

# 验证
kratos version
```

### 方式二：直接下载

```bash
# 下载
VERSION="v1.1.0"
curl -LO "https://github.com/ory/kratos/releases/download/${VERSION}/kratos_${VERSION#v}_darwin_amd64.tar.gz"

# 解压
tar -xzf "kratos_${VERSION#v}_darwin_amd64.tar.gz"

# 移动到 bin
mkdir -p bin
mv kratos bin/

# 添加执行权限
chmod +x bin/kratos
```

## 🔍 验证安装

```bash
# 查看版本
kratos version
# 或
./bin/kratos version

# 查看帮助
kratos help

# 测试命令
kratos migrate sql --help
```

预期输出：
```
Version:    v1.1.0
Git Hash:   xxx
Build Time: xxx
```

## 📋 版本选择建议

| 版本 | 状态 | 推荐 | 说明 |
|-----|------|------|------|
| **v1.1.0** | 稳定 | ✅ | 当前推荐版本 |
| v1.0.0 | 稳定 | ✅ | 长期支持版本 |
| v0.13.x | 旧版 | ⚠️ | 不推荐 |
| main | 开发 | ❌ | 不稳定 |

**推荐使用**: v1.1.0 或 v1.0.0

## 🔧 配置环境变量（可选）

### Windows

```powershell
# 添加到 PATH（永久）
$env:Path += ";D:\Work\h2os.cloud\one-auth\bin"
[Environment]::SetEnvironmentVariable("Path", $env:Path, "User")

# 验证
kratos version
```

### Linux/macOS

```bash
# 添加到 ~/.bashrc 或 ~/.zshrc
echo 'export PATH="$HOME/path/to/one-auth/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc

# 验证
kratos version
```

## 🐳 使用 Docker（备选）

如果无法安装可执行文件，可以使用 Docker：

```bash
# 拉取镜像
docker pull oryd/kratos:v1.1.0

# 运行（别名）
docker run --rm oryd/kratos:v1.1.0 version

# 创建别名
alias kratos='docker run --rm -it --network host -v $(pwd):/workspace -w /workspace oryd/kratos:v1.1.0'

# 使用
kratos version
```

## ❓ 常见问题

### Q: 下载速度慢？

使用 GitHub 镜像：
```bash
# ghproxy 加速
https://ghproxy.com/https://github.com/ory/kratos/releases/download/...
```

### Q: Windows 提示"无法运行"？

右键 → 属性 → 解除锁定

或运行：
```powershell
Unblock-File bin\kratos.exe
```

### Q: 如何更新？

重复下载步骤，覆盖旧版本即可。

### Q: 如何从源码编译？

```bash
git clone https://github.com/ory/kratos.git
cd kratos
go build -tags sqlite -o kratos .
```

## 📚 相关资源

- **官方文档**: https://www.ory.sh/docs/kratos
- **GitHub**: https://github.com/ory/kratos
- **Release Notes**: https://github.com/ory/kratos/releases
- **社区论坛**: https://github.com/ory/kratos/discussions

---

**提示**: 下载完成后，返回 [LOCAL_TESTING.md](LOCAL_TESTING.md) 继续本地测试配置。
