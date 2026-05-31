# PC-Monitor-Eink 项目进度

> 最后更新: 2026-05-31

## 概述

**项目目标**: 构建墨水屏电脑监控设备，通过WiFi显示CPU/内存/GPU/磁盘状态

**当前状态**: 软件实现完成，等待硬件采购和组装

---

## 功能实现状态

### ✅ 已完成

| 模块 | 功能 | 文件 | 状态 |
|------|------|------|------|
| **Go后端** | CPU监控 | `backend/system/cpu_linux.go` | ✅ |
| | 内存监控 | `backend/system/memory_linux.go` | ✅ |
| | GPU监控 | `backend/system/gpu.go` | ✅ |
| | 磁盘监控 | `backend/system/disk.go` | ✅ |
| | HTTP API | `backend/api/handlers.go` | ✅ |
| | 后台采集 | `backend/api/handlers.go` | ✅ |
| **ESP32固件** | WiFi连接 | `firmware/src/network.cpp` | ✅ |
| | HTTP轮询 | `firmware/src/network.cpp` | ✅ |
| | 墨水屏驱动 | `firmware/src/display.cpp` | ✅ |
| | 布局A (2x2网格) | `firmware/src/display.cpp` | ✅ |
| | 布局B (横向列表) | `firmware/src/display.cpp` | ✅ |
| | 布局C (2行) | `firmware/src/display.cpp` | ✅ |
| | 深度休眠 | `firmware/src/main.cpp` | ✅ |
| **文档** | 设计规范 | `docs/superpowers/specs/2026-05-31-pc-monitor-eink-design.md` | ✅ |
| | 实现计划 | `docs/superpowers/plans/2026-05-31-pc-monitor-eink-implementation.md` | ✅ |
| | README | `README.md` | ✅ |

### ❌ 未完成

| 模块 | 功能 | 优先级 |
|------|------|--------|
| **硬件** | 采购ESP32、墨水屏等组件 | 高 |
| **硬件** | 3D打印外壳设计与制作 | 中 |
| **硬件** | 焊接组装 | 高 |
| **固件** | 实际设备测试 | 高 |
| **后端** | 编译验证（Go未安装） | 中 |

---

## 代码文件结构

```
pc-monitor-eink/
├── backend/
│   ├── go.mod
│   ├── main.go              # HTTP服务入口 :8080
│   ├── api/
│   │   └── handlers.go      # API处理器、Collector
│   └── system/
│       ├── cpu_linux.go     # CPU监控 (Linux)
│       ├── cpu_darwin.go    # CPU监控 (Mac)
│       ├── cpu_windows.go   # CPU监控 (Windows)
│       ├── memory_linux.go  # 内存监控 (Linux)
│       ├── memory_darwin.go # 内存监控 (Mac)
│       ├── memory_windows.go# 内存监控 (Windows)
│       ├── gpu.go           # GPU监控 (NVIDIA/AMD/Intel)
│       └── disk.go          # 磁盘监控
├── firmware/
│   ├── platformio.ini
│   ├── src/
│   │   ├── config.h         # WiFi配置
│   │   ├── main.cpp         # 主循环
│   │   ├── network.cpp      # WiFi+HTTP
│   │   ├── network.h
│   │   ├── display.cpp      # 墨水屏+3种布局
│   │   └── display.h
│   └── data/
│       └── config.json
├── docs/
│   ├── specs/
│   │   └── 2026-05-31-pc-monitor-eink-design.md
│   └── plans/
│       └── 2026-05-31-pc-monitor-eink-implementation.md
└── README.md
```

---

## Git 提交记录

```
ae6ccf9 docs: add README
683f248 feat: add main firmware loop with deep sleep
b6e3fd2 feat: add e-ink display module with 3 layouts
92a1b6f feat: init ESP32 firmware project
8780553 feat: add WiFi and HTTP client module
c5a12cd Refactor collector to fix config update and improve testability
67ac7e6 feat: integrate API handlers with system collectors
a6230c1 Fix memory dispatcher build tags (import ordering, buffer overflow)
3ad9c8f feat: add memory monitoring
b75a70e Fix memory dispatcher build tags
a696e97e0431c932b fix: consolidate build tags in cpu.go dispatcher
8d4f9d9 fix: consolidate build tags in cpu.go dispatcher
a9d785db45eb64532 feat: add CPU monitoring for current platform
504d466 Fix spec compliance issues in backend API
ac24c556993005f5c Fix spec compliance issues in backend API
```

---

## 下一步行动

### 高优先级 (立即行动)

1. **安装 Go** - 在电脑上运行后端服务
   ```bash
   # macOS
   brew install go
   # Linux
   sudo apt install golang
   ```

2. **测试后端**
   ```bash
   cd backend
   go build -o pcm .
   ./pcm
   curl http://localhost:8080/health
   ```

3. **配置WiFi** - 修改 `firmware/src/config.h`
   ```cpp
   #define WIFI_SSID "你的WiFi名称"
   #define WIFI_PASSWORD "你的WiFi密码"
   #define SERVER_HOST "电脑IP"
   ```

### 中优先级 (本周)

4. **采购硬件**
   - ESP32-WROOM-32 开发板
   - 2.9寸墨水屏 (GDEH029A1)
   - USB-C 模块

5. **安装 PlatformIO**
   ```bash
   pip install platformio
   ```

6. **编译固件**
   ```bash
   cd firmware
   pio run
   ```

### 低优先级 (后续)

7. **3D外壳设计** - 需要设计STL文件
8. **实际组装** - 焊接和安装

---

## 已知问题

1. **Go 未安装** - 无法在当前环境编译验证后端
2. **PlatformIO 工具链下载慢** - 首次编译需要下载ESP32工具链
3. **WiFi配置硬编码** - 固件需要重新编译才能改WiFi

---

## API 端点

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/status` | GET | 返回 {cpu, memory, gpu, disk} |
| `/api/config` | GET | 获取配置 |
| `/api/config` | POST | 更新配置 (JSON) |
| `/health` | GET | 返回 "OK" |

---

*此文件由 superpowers:subagent-driven-development 自动生成*