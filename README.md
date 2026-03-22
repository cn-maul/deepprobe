# DeepProbe (洞玄)

**CLI 命令**: `dxprobe`

DeepProbe 是一个基于 Go 1.26+ 开发的高效本地 CLI 工具，专为 AI Agent、自动化脚本和技术支持场景设计。它负责安全、无感、深度地采集当前计算机的软硬件配置信息、运行时环境信息和基础系统状态，并以稳定、可机读、可扩展的结构化数据 (JSON) 输出给调用方。

## 特性

- **AI 友好**: 提供完全确定性的稳定 JSON 输出
- **按需探测**: 支持高度模块化的探测，可指定单个或多个模块
- **跨平台兼容**: 统一底层差异，支持 Windows 与 Linux
- **最小权限与安全**: 在最小权限原则下尽可能完成信息采集
- **声明式诊断**: 支持基于配置文件的预安装检查与规则化诊断
- **工程级鲁棒性**: 具备明确的隐私边界、严格的超时控制、完善的错误模型

## 安装

### 从源码构建

```bash
git clone https://github.com/cn-maul/deepprobe.git
cd deepprobe
go mod tidy
go build -o dxprobe ./cmd/dxprobe
```

### 下载预编译二进制

从 [Releases](https://github.com/cn-maul/deepprobe/releases) 页面下载对应平台的二进制文件。

## 快速开始

### 基础采集

```bash
# 采集所有模块信息 (JSON 格式)
dxprobe collect

# 采集所有模块信息 (文本格式)
dxprobe collect --format text

# 输出到文件
dxprobe collect --output result.json
```

### 指定模块

```bash
# 只采集 CPU 和内存信息
dxprobe collect --modules cpu,memory

# 深度探测单个模块
dxprobe inspect network
```

### 全局参数

```bash
# 设置超时时间
dxprobe collect --timeout 5

# 静默模式
dxprobe collect --quiet

# 包含敏感数据 (不脱敏)
dxprobe collect --include-sensitive

# 设置日志级别
dxprobe collect --log-level debug
```

### 版本和 Schema

```bash
# 查看版本信息
dxprobe version

# 查看 JSON Schema
dxprobe schema
```

## 探测模块

| 模块 | 描述 |
|------|------|
| `host` | 主机名、当前用户、时区、语言、运行时间、权限级别、机器 ID(脱敏) |
| `os` | 操作系统家族、发行版、版本、内核版本、架构、虚拟化角色 |
| `cpu` | 厂商、型号、物理核心数、逻辑核心数、频率、指令集 |
| `memory` | 总内存、可用内存、已用内存、Swap 总量、Swap 已用量 |
| `disk` | 磁盘分区、挂载点、文件系统、总容量/剩余/已用 |
| `network` | 网卡列表、状态、IPv4/IPv6、DNS 服务器 (MAC 地址默认脱敏) |
| `runtime` | Go、Python、Node.js、Java、Docker 版本检测 |

## JSON 输出示例

```json
{
  "schema_version": "1.0.0",
  "tool_version": "0.1.0",
  "collected_at": "2024-05-22T10:00:00Z",
  "duration_ms": 125,
  "host_context": {
    "hostname": "example-host",
    "platform": "windows",
    "arch": "amd64"
  },
  "modules": {
    "cpu": {
      "status": "ok",
      "data": {
        "vendor": "Intel64 Family 6 Model 142",
        "model": "Intel(R) Core(TM) i7-1065G7 CPU @ 1.30GHz",
        "physical_cores": 4,
        "logical_cores": 8,
        "frequency_mhz": 1300,
        "instruction_sets": ["SSE", "SSE2", "AVX"]
      },
      "meta": {
        "duration_ms": 12,
        "privilege": "user",
        "source": "kernel32"
      }
    }
  },
  "summary": {
    "status": "ok",
    "total_modules": 7,
    "failed_modules": []
  }
}
```

## 退出码

| 退出码 | 含义 |
|--------|------|
| `0` | 整体成功，所有模块均为 OK |
| `1` | 输入参数/配置错误 |
| `2` | 探测完成但存在部分失败 (Partial) |
| `3` | Profile Check 规则未通过 |
| `4` | 执行环境权限不足 |
| `5` | 程序内部严重异常 |

## 隐私与安全

DeepProbe 遵循隐私优先设计原则:

- **默认脱敏**: MAC 地址、机器 ID 等敏感信息默认进行掩码或散列处理
- **最小权限**: 仅采集必要的系统信息，不越权访问
- **无持久化**: 纯命令行工具，不驻留后台，不写入注册表或系统目录
- **超时控制**: 严格的超时机制，防止任何模块阻塞

## 技术架构

```
+-----------------------------------------------------------+
| CLI Entry Layer (Cobra / Flag Parse / Config Binding)     |
+-----------------------------+-----------------------------+
                              |
                              v
+-----------------------------+-----------------------------+
| Application Core (Orchestrator)                           |
| - collect / check / Context Management / Timeout Control  |
+---------+-------------------+-------------------+---------+
          |                   |                   |
          v                   v                   v
+---------+--------+ +--------+--------+ +--------+---------+
| Output Layer     | | Probe Registry  | | Rule Engine      |
| (JSON / Text /   | | (Module Dispatch| | (CEL Evaluator / |
| Sanitizer)       | | / Concurrency)  | | Profile Parser)  |
+---------+--------+ +--------+--------+ +--------+---------+
                              |
        +---------------------+---------------------+
        |                     |                     |
        v                     v                     v
+-------+--------+    +-------+--------+    +-------+-------+
| OS Probe       |    | CPU Probe      |    | Network Probe | ...
+-------+--------+    +-------+--------+    +-------+-------+
        |                     |                     |
        v                     v                     v
+-------+---------------------+---------------------+-------+
| Platform Adaptor (Linux / Windows / macOS OS-Specifics)   |
+-----------------------------------------------------------+
```

## 开发

### 项目结构

```
dxprobe/
├── cmd/
│   └── dxprobe/              # CLI 入口与命令注册
├── internal/
│   ├── app/                  # 应用层：组装和调度
│   ├── domain/               # 领域模型：结构体、接口、错误码
│   ├── probe/                # 探针层：具体探测逻辑
│   │   ├── host/
│   │   ├── os/
│   │   ├── cpu/
│   │   ├── memory/
│   │   ├── disk/
│   │   ├── network/
│   │   └── runtime/
│   ├── config/               # 全局配置
│   ├── logger/               # 标准化日志
│   └── platform/             # OS 底层适配
├── schemas/                  # JSON Schema 文件
├── profiles/                 # YAML 检查规则库
└── README.md
```

### 构建发布版本

```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o dxprobe.exe ./cmd/dxprobe

# Linux
GOOS=linux GOARCH=amd64 go build -o dxprobe ./cmd/dxprobe

# macOS
GOOS=darwin GOARCH=amd64 go build -o dxprobe ./cmd/dxprobe
```

## 路线图

- [x] v0.1.0: 实现 `collect` 和 `inspect`，支持 7 大基础核心模块
- [ ] v0.2.0: 引入 `check` 命令与 YAML 规则加载，集成 CEL 引擎
- [ ] v0.3.0: 完整支持 macOS，基础 GPU 探测
- [ ] v0.4.0: 模块化插件支持 (WASM 或独立脚本探针)

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request!

项目地址：https://github.com/cn-maul/deepprobe
