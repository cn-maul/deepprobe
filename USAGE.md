# DeepProbe (洞玄) 快速使用指南

## 安装

### Windows
```powershell
# 下载并运行
.\dxprobe.exe collect
```

### Linux/macOS
```bash
chmod +x dxprobe
./dxprobe collect
```

## 常用命令

### 1. 基础系统信息采集
```bash
# 采集所有模块 (JSON 格式)
dxprobe collect

# 采集所有模块 (文本格式)
dxprobe collect --format text

# 输出到文件
dxprobe collect --output system_info.json
```

### 2. 指定模块采集
```bash
# 只采集 CPU 和内存
dxprobe collect --modules cpu,memory

# 只采集网络信息
dxprobe collect --modules network
```

### 3. 深度探测单个模块
```bash
# 查看 CPU 详细信息
dxprobe inspect cpu

# 查看磁盘信息
dxprobe inspect disk
```

### 4. 包含敏感数据
```bash
# 默认情况下 MAC 地址等敏感数据会被脱敏
# 使用以下命令输出原始数据
dxprobe collect --include-sensitive
```

### 5. 设置超时
```bash
# 设置全局超时为 5 秒
dxprobe collect --timeout 5
```

### 6. 调试模式
```bash
# 输出详细日志
dxprobe collect --log-level debug
```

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
        "vendor": "Intel64 Family 6",
        "model": "Intel(R) Core(TM) i7",
        "physical_cores": 4,
        "logical_cores": 8,
        "frequency_mhz": 2600,
        "instruction_sets": ["SSE", "SSE2", "AVX"]
      },
      "meta": {
        "duration_ms": 12,
        "privilege": "user",
        "source": "runtime"
      }
    },
    "memory": {
      "status": "ok",
      "data": {
        "total_bytes": 17179869184,
        "available_bytes": 8589934592,
        "used_bytes": 8589934592,
        "swap_total": 4294967296,
        "swap_used": 1073741824
      }
    }
  },
  "summary": {
    "status": "ok",
    "total_modules": 7
  }
}
```

## 探测模块说明

| 模块 | 描述 | 采集数据 |
|------|------|----------|
| `host` | 主机信息 | 主机名、当前用户、时区、语言、运行时间、权限级别、机器 ID(脱敏) |
| `os` | 操作系统 | 操作系统家族、发行版、版本、内核版本、架构、虚拟化角色 |
| `cpu` | 处理器 | 厂商、型号、物理核心数、逻辑核心数、频率、指令集 |
| `memory` | 内存 | 总内存、可用内存、已用内存、Swap 总量、Swap 已用量 |
| `disk` | 磁盘 | 磁盘分区、挂载点、文件系统、总容量/剩余/已用 |
| `network` | 网络 | 网卡列表、状态、IPv4/IPv6、DNS 服务器 (MAC 地址默认脱敏) |
| `runtime` | 运行时 | Go、Python、Node.js、Java、Docker 版本检测 |

## 退出码说明

| 退出码 | 含义 |
|--------|------|
| `0` | 整体成功，所有模块均为 OK |
| `1` | 输入参数/配置错误 |
| `2` | 探测完成但存在部分失败 (Partial) |
| `3` | Profile Check 规则未通过 |
| `4` | 执行环境权限不足 |
| `5` | 程序内部严重异常 |

## AI Agent 集成示例

### 作为 MCP Tool 调用
```javascript
// 在 AI Agent 中调用
const result = await exec('dxprobe collect --format json');
const systemInfo = JSON.parse(result.stdout);

// 分析系统配置
console.log(`System: ${systemInfo.host_context.platform}/${systemInfo.host_context.arch}`);
console.log(`CPU Cores: ${systemInfo.modules.cpu.data.logical_cores}`);
console.log(`Memory: ${Math.round(systemInfo.modules.memory.data.total_bytes / 1024 / 1024 / 1024)}GB`);
```

### Python 集成
```python
import subprocess
import json

# 执行系统探测
result = subprocess.run(['dxprobe', 'collect', '--format', 'json'], 
                       capture_output=True, text=True)
system_info = json.loads(result.stdout)

# 检查是否满足 AI 运行要求
memory_gb = system_info['modules']['memory']['data']['total_bytes'] / (1024**3)
if memory_gb >= 16:
    print("✓ Memory requirement met")
else:
    print(f"✗ Insufficient memory: {memory_gb:.1f}GB (required: 16GB)")
```

## 性能指标

- **采集速度**: 基础采集通常在 100-200ms 内完成
- **并发执行**: 所有探测模块并行执行
- **超时控制**: 单模块硬超时 1 秒，全局超时默认 3 秒
- **资源占用**: 内存占用 < 10MB，CPU 使用率 < 5%

## 隐私与安全

DeepProbe 遵循隐私优先设计原则:

- ✅ 默认脱敏敏感数据 (MAC 地址、机器 ID 等)
- ✅ 只读系统信息，不修改任何系统配置
- ✅ 无持久化，不驻留后台
- ✅ 无网络请求，纯本地执行
- ✅ 开源代码，透明可审计

## 故障排除

### 问题：某些模块返回空数据
**解决**: 检查权限，某些系统信息可能需要管理员权限

### 问题：执行超时
**解决**: 增加超时时间 `dxprobe collect --timeout 10`

### 问题：JSON 解析失败
**解决**: 确保使用 `--format json` 参数，检查输出是否被日志污染

## 更多信息

- 完整文档：README.md
- 设计文档：设计文档.md
- 项目主页：https://github.com/cn-maul/deepprobe
