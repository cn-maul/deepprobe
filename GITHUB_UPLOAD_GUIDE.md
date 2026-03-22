# DeepProbe GitHub 上传指南

## 项目信息

- **项目名称**: DeepProbe (洞玄)
- **GitHub 地址**: https://github.com/cn-maul/deepprobe
- **版本**: v0.1.0 (MVP)

## 方法一：使用初始化脚本（推荐）

### Windows
```powershell
# 运行 Git 初始化脚本
.\init-git.bat

# 然后推送到 GitHub
git push -u origin main
```

### Linux/macOS
```bash
# 添加执行权限
chmod +x init-git.sh

# 运行初始化脚本
./init-git.sh

# 推送到 GitHub
git push -u origin main
```

## 方法二：手动上传

### 步骤 1: 初始化 Git 仓库
```bash
cd c:\Users\dogge\Desktop\DongXuan
git init
```

### 步骤 2: 添加远程仓库
```bash
git remote add origin https://github.com/cn-maul/deepprobe.git
```

### 步骤 3: 添加所有文件
```bash
git add .
```

### 步骤 4: 创建初始提交
```bash
git commit -m "Initial commit: DeepProbe v0.1.0 MVP

- Complete system detection tool for AI Agents
- 7 core probe modules: host, os, cpu, memory, disk, network, runtime
- Cross-platform support: Windows and Linux
- JSON and Text output formats
- Privacy-first design with automatic data masking
- Concurrent execution with timeout control

Project: https://github.com/cn-maul/deepprobe"
```

### 步骤 5: 推送到 GitHub
```bash
# 如果默认分支是 main
git branch -M main
git push -u origin main

# 如果默认分支是 master
git branch -M master
git push -u origin master
```

## 方法三：使用 GitHub Desktop

1. 打开 GitHub Desktop
2. 选择 `File` > `Add local repository`
3. 选择项目目录：`c:\Users\dogge\Desktop\DongXuan`
4. 点击 `Create repository`
5. 点击 `Publish repository`
6. 输入仓库名称：`deepprobe`
7. 取消勾选 "Keep this code private"（如果希望公开）
8. 点击 `Publish repository`

## 方法四：使用 GitHub CLI

```bash
# 登录 GitHub
gh auth login

# 创建并推送仓库
gh repo create deepprobe --public --source=. --push
```

## 验证上传

上传完成后，访问 https://github.com/cn-maul/deepprobe 查看仓库。

## 后续操作

### 创建 Release
1. 访问 https://github.com/cn-maul/deepprobe/releases
2. 点击 "Create a new release"
3. Tag version: `v0.1.0`
4. Release title: `v0.1.0 - Initial MVP Release`
5. 描述发布说明
6. 上传各平台的二进制文件
7. 点击 "Publish release"

### 构建发布版本
```bash
# Windows
.\build.bat

# Linux/macOS
./build.sh

# 上传 dist/ 目录中的所有文件到 Release
```

## 项目结构说明

上传后的项目结构：

```
deepprobe/
├── cmd/
│   └── dxprobe/          # CLI 入口
├── internal/             # 核心代码
│   ├── app/
│   ├── config/
│   ├── domain/
│   ├── logger/
│   └── probe/           # 探测模块
├── schemas/             # JSON Schema
├── profiles/            # 配置文件
├── .gitignore
├── build.bat            # Windows 构建脚本
├── build.sh             # Linux 构建脚本
├── go.mod               # Go 模块定义
├── README.md            # 项目说明
├── USAGE.md             # 使用指南
├── QUICK_REFERENCE.md   # 快速参考
├── RELEASE_NOTES.md     # 发布说明
└── PROJECT_STATUS.md    # 项目状态
```

## 常见问题

### Q: 推送失败，提示权限错误？
A: 确保您已正确配置 GitHub 认证：
```bash
# 使用 HTTPS
git config --global credential.helper wincred  # Windows
git config --global credential.helper osxkeychain  # macOS
git config --global credential.helper libsecret  # Linux

# 或使用 SSH
ssh-keygen -t ed25519 -C "your_email@example.com"
# 然后将公钥添加到 GitHub: https://github.com/settings/keys
```

### Q: 默认分支名称不对？
A: 使用以下命令切换：
```bash
git branch -M main  # 或 master
```

### Q: 如何检查远程仓库配置？
A: 运行：
```bash
git remote -v
# 应该显示:
# origin  https://github.com/cn-maul/deepprobe.git (fetch)
# origin  https://github.com/cn-maul/deepprobe.git (push)
```

## 完整上传流程示例

```powershell
# 1. 进入项目目录
cd c:\Users\dogge\Desktop\DongXuan

# 2. 初始化 Git
git init

# 3. 添加远程仓库
git remote add origin https://github.com/cn-maul/deepprobe.git

# 4. 添加所有文件
git add .

# 5. 创建提交
git commit -m "Initial commit: DeepProbe v0.1.0"

# 6. 设置分支名称
git branch -M main

# 7. 推送到 GitHub
git push -u origin main

# 8. 创建标签
git tag v0.1.0
git push origin v0.1.0
```

## 下一步

上传成功后：

1. ✅ 在 GitHub 上创建 Release
2. ✅ 添加项目描述和主题标签
3. ✅ 配置 GitHub Pages（可选）
4. ✅ 设置 CI/CD 工作流（可选）
5. ✅ 邀请协作者（如需要）

---

**项目地址**: https://github.com/cn-maul/deepprobe
