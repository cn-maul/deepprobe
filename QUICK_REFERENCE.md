# DeepProbe (洞玄) 快速参考卡

## 命令速查

### 基础命令
```bash
dxprobe collect                    # 采集所有模块
dxprobe collect --format text      # 文本格式输出
dxprobe collect --output r.json    # 输出到文件
dxprobe inspect <module>           # 探测单模块
dxprobe version                    # 版本信息
dxprobe schema                     # JSON Schema
dxprobe --help                     # 帮助信息
```

### 常用参数
```bash
--format <json|text>              # 输出格式
--modules <cpu,memory,disk>       # 指定模块
--timeout <seconds>               # 超时设置 (默认 3s)
--output <file>                   # 输出文件
--include-sensitive               # 包含敏感数据
--log-level <debug|info|warn>     # 日志级别
--quiet                           # 静默模式
```

## 探测模块

| 模块 | 说明 | 关键数据 |
|------|------|----------|
| host | 主机信息 | hostname, user, uptime, timezone |
| os | 操作系统 | family, version, kernel, arch |
| cpu | 处理器 | cores, frequency, instruction sets |
| memory | 内存 | total, available, used, swap |
| disk | 磁盘 | drives, mount points, capacity |
| network | 网络 | interfaces, IPs, DNS, MAC(脱敏) |
| runtime | 运行时 | Go, Python, Node.js, Java, Docker |

## JSON 输出结构

```json
{
  "schema_version": "1.0.0",
  "tool_version": "0.1.0",
  "collected_at": "2024-05-22T10:00:00Z",
  "duration_ms": 125,
  "host_context": {
    "hostname": "example",
    "platform": "windows",
    "arch": "amd64"
  },
  "modules": { ... },
  "summary": {
    "status": "ok",
    "total_modules": 7
  }
}
```

## 退出码

| Code | 含义 |
|------|------|
| 0 | 成功 |
| 1 | 参数错误 |
| 2 | 部分失败 |
| 3 | 规则检查失败 |
| 4 | 权限不足 |
| 5 | 内部错误 |

## AI Agent 集成

### Python
```python
import subprocess, json

result = subprocess.run(
    ['dxprobe', 'collect', '--format', 'json'],
    capture_output=True, text=True
)
info = json.loads(result.stdout)

# 使用数据
cpu_cores = info['modules']['cpu']['data']['logical_cores']
memory_gb = info['modules']['memory']['data']['total_bytes'] / 1e9
```

### Node.js
```javascript
const { execSync } = require('child_process');
const info = JSON.parse(execSync('dxprobe collect --format json'));

console.log(`OS: ${info.host_context.platform}`);
console.log(`CPU: ${info.modules.cpu.data.logical_cores} cores`);
```

### PowerShell
```powershell
$info = dxprobe collect --format json | ConvertFrom-Json
Write-Host "OS: $($info.host_context.platform)"
Write-Host "Memory: $([math]::Round($info.modules.memory.data.total_bytes/1GB, 1)) GB"
```

## 典型用例

### 1. AI Agent 系统感知
```bash
# AI 调用前获取系统上下文
dxprobe collect --format json > context.json
```

### 2. 安装前检查
```bash
# 检查系统要求
dxprobe collect --modules cpu,memory --format json
```

### 3. 故障诊断
```bash
# 收集系统信息用于诊断
dxprobe collect --output diagnostic.json
```

### 4. 资产盘点
```bash
# 批量采集设备信息
dxprobe collect --format json | jq '.modules'
```

## 性能指标

- ⚡ 采集速度：~150-200ms (全模块)
- 💾 内存占用：< 10MB
- 🖥️ CPU 使用：< 5%
- 🔄 并发执行：7 模块并行

## 隐私保护

✅ 默认脱敏:
- MAC 地址 → `AA:BB:CC:**:**:**`
- 机器 ID → SHA256 散列

✅ 可选输出原始数据:
```bash
dxprobe collect --include-sensitive
```

## 构建命令

### Windows
```powershell
go build -o dxprobe.exe ./cmd/dxprobe
```

### Linux/macOS
```bash
go build -o dxprobe ./cmd/dxprobe
```

### 跨平台
```bash
# Windows
GOOS=windows GOARCH=amd64 go build -o dxprobe.exe

# Linux
GOOS=linux GOARCH=amd64 go build -o dxprobe

# macOS
GOOS=darwin GOARCH=amd64 go build -o dxprobe
```

## 文件输出

```bash
# 输出到文件
dxprobe collect --output result.json

# 追加到日志
dxprobe collect --format text >> system.log

# 管道处理
dxprobe collect --format json | jq '.modules.cpu.data'
```

## 调试技巧

```bash
# 查看详细日志
dxprobe collect --log-level debug

# 静默模式 (仅输出结果)
dxprobe collect --quiet

# 测试单个模块
dxprobe inspect network

# 验证 JSON 格式
dxprobe collect --format json | python -m json.tool
```

## 常见问题

**Q: 某些字段为空？**  
A: 可能需要管理员权限，或该平台不支持

**Q: 执行超时？**  
A: 增加超时时间 `--timeout 10`

**Q: JSON 解析失败？**  
A: 确保使用 `--format json`，检查输出是否完整

## 更多信息

- 📖 完整文档：`README.md`
- 📝 使用指南：`USAGE.md`
- 📊 项目状态：`PROJECT_STATUS.md`
- 🏗️ 设计文档：`设计文档.md`
- 🌐 项目主页：https://github.com/cn-maul/deepprobe

---

**DeepProbe v0.1.0** | 洞玄 - 洞察玄机
