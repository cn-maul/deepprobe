# DeepProbe 推送到 GitHub 指南

## 当前状态

✅ Git 仓库已初始化  
✅ 远程仓库已添加 (origin: https://github.com/cn-maul/deepprobe.git)  
✅ 所有文件已提交 (commit ID: 55e12f1)  
✅ 分支已重命名为 main  
⚠️ 推送到 GitHub 需要网络连接和认证

## 推送方法

### 方法一：直接推送 (如果已配置 GitHub 认证)

```powershell
# 尝试推送
git push -u origin main
```

### 方法二：使用 GitHub CLI (推荐)

如果您还没有配置 GitHub 认证，使用 GitHub CLI 是最简单的方法:

1. **安装 GitHub CLI**:
   ```powershell
   # 使用 winget 安装
   winget install --id GitHub.cli
   
   # 或使用 chocolatey
   choco install gh
   ```

2. **登录 GitHub**:
   ```powershell
   gh auth login
   ```
   
   按照提示选择:
   - GitHub.com
   - HTTPS
   - Login with a web browser
   - 复制验证码并在浏览器中完成登录

3. **推送代码**:
   ```powershell
   git push -u origin main
   ```

### 方法三：使用 Git Credential Manager

1. **清除可能存在的旧凭据**:
   ```powershell
   # Windows
   cmdkey /list | findstr GitHub | ForEach-Object { cmdkey /delete ($_ -replace '.*:', '') }
   ```

2. **推送代码**:
   ```powershell
   git push -u origin main
   ```
   
   系统会弹出窗口让您输入 GitHub 凭据。

3. **使用 Personal Access Token**:
   - 用户名：您的 GitHub 用户名
   - 密码：Personal Access Token (不是您的 GitHub 密码)
   
   创建 Token 的步骤:
   - 访问 https://github.com/settings/tokens
   - 点击 "Generate new token (classic)"
   - 选择权限：repo (全部勾选)
   - 生成 token 并复制
   - 在推送时使用此 token 作为密码

### 方法四：使用 SSH (高级用户)

1. **生成 SSH 密钥**:
   ```powershell
   ssh-keygen -t ed25519 -C "your_email@example.com"
   ```

2. **添加公钥到 GitHub**:
   - 复制公钥内容：`cat ~/.ssh/id_ed25519.pub`
   - 访问 https://github.com/settings/keys
   - 点击 "New SSH key"
   - 粘贴公钥并保存

3. **更改远程仓库为 SSH**:
   ```powershell
   git remote set-url origin git@github.com:cn-maul/deepprobe.git
   ```

4. **推送**:
   ```powershell
   git push -u origin main
   ```

## 常见问题排查

### 问题 1: 连接被重置 (Connection was reset)
**原因**: 网络连接问题或防火墙阻止

**解决方案**:
- 检查网络连接
- 暂时关闭防火墙或代理
- 尝试使用手机热点
- 使用 GitHub 镜像或加速器

### 问题 2: 认证失败 (Authentication failed)
**原因**: GitHub 凭据过期或不正确

**解决方案**:
```powershell
# 清除旧凭据
git credential-manager erase store
# 或使用
cmdkey /list | findstr GitHub | ForEach-Object { cmdkey /delete ($_ -replace '.*:', '') }

# 然后重新推送
git push -u origin main
```

### 问题 3: 仓库不存在
**原因**: GitHub 上还没有创建此仓库

**解决方案**:
1. 访问 https://github.com/new
2. 仓库名称：`deepprobe`
3. 描述：DeepProbe (洞玄) - System detection tool for AI Agents
4. 选择 Public 或 Private
5. **不要**勾选 "Add a README file" 等选项
6. 点击 "Create repository"
7. 然后执行推送命令

### 问题 4: 权限不足 (Permission denied)
**原因**: 您不是该仓库的协作者

**解决方案**:
- 确认您登录的 GitHub 账号有权限推送到 `cn-maul/deepprobe`
- 如果是组织的仓库，确保您有写入权限
- 或者创建您自己的 fork

## 完整的推送流程 (从零开始)

```powershell
# 1. 确保在正确的目录
cd C:\Users\dogge\Desktop\DongXuan

# 2. 检查 Git 状态
git status
git remote -v

# 3. 安装 GitHub CLI (如果还没有)
winget install --id GitHub.cli

# 4. 登录 GitHub
gh auth login

# 5. 推送
git push -u origin main

# 6. 验证推送成功
git log --oneline -1
```

## 推送成功后的验证

推送成功后，您应该能够:

1. 访问 https://github.com/cn-maul/deepprobe
2. 看到所有提交的文件
3. 查看提交历史
4. 创建第一个 Release

## 下一步操作

推送成功后:

1. **创建第一个 Release**:
   - 访问 https://github.com/cn-maul/deepprobe/releases
   - 点击 "Create a new release"
   - Tag version: `v0.1.0`
   - 上传编译好的二进制文件

2. **完善 README**:
   - 在 GitHub 上编辑 README.md
   - 添加徽章 (badges)
   - 添加截图或演示

3. **配置 GitHub Actions** (可选):
   - 自动构建和测试
   - 自动发布新版本

## 联系支持

如果仍然遇到问题，请参考:
- GitHub 文档：https://docs.github.com/
- Git 文档：https://git-scm.com/doc

---

**项目**: DeepProbe (洞玄)  
**仓库**: https://github.com/cn-maul/deepprobe
