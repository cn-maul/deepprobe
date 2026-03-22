# DeepProbe (洞玄) v0.1.0 发布说明

## 🎉 发布信息

- **版本**: v0.1.0 (MVP)
- **发布日期**: 2024-03-22
- **CLI 命令**: `dxprobe`
- **开发语言**: Go 1.25+

## ✨ 核心功能

### 系统探测模块 (7 个)

#### 1. Host (主机信息)
- 主机名、当前用户
- 时区、语言环境
- 系统运行时间
- 权限级别
- 机器 ID (自动脱敏)

#### 2. OS (操作系统)
- 操作系统家族
- 发行版信息
- 版本号
- 内核版本
- CPU 架构
- 虚拟化角色识别

#### 3. CPU (处理器)
- 厂商、型号
- 物理/逻辑核心数
- 工作频率
- 指令集支持 (SSE, AVX 等)

#### 4. Memory (内存)
- 总内存容量
- 可用内存
- 已用内存
- Swap 分区信息

#### 5. Disk (磁盘)
- 磁盘分区列表
- 挂载点
- 文件系统类型
- 总容量/剩余/已用

#### 6. Network (网络)
- 网卡接口列表
- IPv4/IPv6 地址
- DNS 服务器
- MAC 地址 (自动脱敏)
- 接口状态

#### 7. Runtime (运行时环境)
- Go 版本检测
- Python 版本检测
- Node.js 版本检测
- Java 版本检测
- Docker 版本检测

### CLI 命令

#### collect - 系统信息采集
```bash
# 采集所有模块
dxprobe collect

# 指定模块
dxprobe collect --modules cpu,memory

# 输出到文件
dxprobe collect --output result.json

# 文本格式
dxprobe collect --format text
```

#### inspect - 深度探测单模块
```bash
dxprobe inspect cpu
dxprobe inspect network
```

#### version - 版本信息
```bash
dxprobe version
```

#### schema - JSON Schema
```bash
dxprobe schema
```

## 🔧 技术特性

### 跨平台支持
- ✅ Windows (完整支持)
- ✅ Linux (完整支持)
- ⏳ macOS (框架就绪)

### 输出格式
- **JSON** (默认): 完全结构化的机器可读格式
- **Text**: 人类可读的报告格式

### 隐私保护
- 默认 MAC 地址脱敏：`AA:BB:CC:**:**:**`
- 默认机器 ID 散列化
- 可选 `--include-sensitive` 输出原始数据

### 性能指标
- ⚡ 采集速度：~150-200ms (全模块)
- 💾 内存占用：< 10MB
- 🖥️ CPU 使用：< 5%
- 🔄 并发执行：7 模块并行

### 错误处理
- 完善的退出码系统 (0-5)
- 结构化错误对象
- 模块失败隔离机制
- 严格的超时控制

## 📦 安装方式

### 从源码构建

```bash
# 克隆仓库
git clone https://github.com/cn-maul/deepprobe.git
cd deepprobe

# 安装依赖
go mod tidy

# 构建
go build -o dxprobe ./cmd/dxprobe

# 运行
./dxprobe collect
```

### 下载预编译版本

从 [Releases](https://github.com/cn-maul/deepprobe/releases) 下载对应平台的二进制文件。

## 📖 使用文档

- **README.md** - 项目介绍和完整文档
- **USAGE.md** - 详细使用指南
- **QUICK_REFERENCE.md** - 快速参考卡片
- **PROJECT_STATUS.md** - 项目状态报告
- **设计文档.md** - 原始设计规格

## 🚀 快速开始

### 基础使用
```bash
# 查看帮助
dxprobe --help

# 采集系统信息
dxprobe collect

# 查看 CPU 信息
dxprobe inspect cpu

# 输出为 JSON 文件
dxprobe collect --output system.json
```

### AI Agent 集成
```python
import subprocess
import json

# 执行系统探测
result = subprocess.run(
    ['dxprobe', 'collect', '--format', 'json'],
    capture_output=True, text=True
)

# 解析结果
info = json.loads(result.stdout)

# 使用数据
print(f"CPU Cores: {info['modules']['cpu']['data']['logical_cores']}")
print(f"Memory: {info['modules']['memory']['data']['total_bytes'] / 1e9:.1f}GB")
```

## 📋 依赖项

### 运行时依赖
- Go 1.25+
- github.com/spf13/cobra (CLI 框架)
- golang.org/x/sync (并发控制)

### 系统要求
- **Windows**: Windows 7+
- **Linux**: Kernel 2.6.32+
- **macOS**: macOS 10.12+ (待测试)

## 🔍 测试验证

运行测试套件:
```bash
# Windows
.\test.bat

# Linux/macOS
./test.sh
```

## 📝 变更日志

### v0.1.0 (2024-03-22) - MVP 版本

#### 新增
- ✅ 7 大核心探测模块
- ✅ collect/inspect/version/schema 命令
- ✅ JSON/Text双格式输出
- ✅ Windows/Linux跨平台支持
- ✅ 隐私脱敏机制
- ✅ 完善的错误处理
- ✅ 并发执行优化
- ✅ 超时控制机制

#### 技术实现
- 基于 Cobra 的 CLI 框架
- 模块化探针架构
- 平台适配层设计
- Context 超时控制
- errgroup 并发管理

#### 已知限制
- CPU vendor/model 在 Windows 下暂时为空
- GPU 探测暂不支持
- macOS 平台待完整测试
- CEL 规则引擎待 v0.2.0 实现

## 🎯 后续计划

### v0.2.0 (Rule Engine)
- [ ] CEL 规则检查引擎
- [ ] `check` 命令实现
- [ ] YAML 配置文件支持
- [ ] 预定义规则模板 (AI 运行环境检查等)

### v0.3.0 (Expansion)
- [ ] macOS 完整支持与测试
- [ ] GPU 探测 (NVIDIA/AMD)
- [ ] 更多运行时环境检测
- [ ] 容器环境识别增强

### v0.4.0 (Extensibility)
- [ ] WASM 插件支持
- [ ] 自定义脚本探针
- [ ] 配置文件增强
- [ ] 输出格式扩展

## 🤝 贡献

欢迎提交 Issue 和 Pull Request!

### 开发环境设置
```bash
git clone https://github.com/cn-maul/deepprobe.git
cd deepprobe
go mod tidy
go test ./...
```

### 构建发布版本
```bash
# 使用构建脚本
./build.sh      # Linux/macOS
.\build.bat     # Windows

# 或手动构建
GOOS=windows GOARCH=amd64 go build -o dxprobe_windows.exe
GOOS=linux GOARCH=amd64 go build -o dxprobe_linux
GOOS=darwin GOARCH=amd64 go build -o dxprobe_darwin
```

## 📄 许可证

MIT License

## 🙏 致谢

感谢所有贡献者和使用者!

---

**DeepProbe (洞玄)** - 洞察玄机，为 AI 提供上帝视角的系统感知能力

**项目主页**: https://github.com/cn-maul/deepprobe  
**问题反馈**: https://github.com/cn-maul/deepprobe/issues
