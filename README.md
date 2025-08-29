# go-log-writer

🚀 **高性能日志扩展库** - 为 [go-log](https://github.com/xpwu/go-log) 提供多种高性能Writer实现

## ✨ 特性

- 🔥 **AsyncWriter**: 异步批量写入，支持百万级TPS
- 💾 **CrashWriter**: 崩溃日志转储，只在需要时保存日志 
- ⚡ **零侵入**: 完全兼容go-log，只需一行代码切换
- 🛡️ **生产就绪**: 包含背压控制、优雅关闭、错误处理

## 📦 安装

```bash
go get github.com/langgexyz/go-log-writer
```

## 🎯 快速开始

### CrashWriter - 崩溃日志

只在需要时才保存日志到文件，平时零IO开销：

```go
package main

import (
    "github.com/xpwu/go-log/log"
    "github.com/langgexyz/go-log-writer/writers"
)

func main() {
    // 一行代码启用崩溃日志
    writers.EnableCrashLog() 
    
    // 正常使用日志，完全不需要改变现有代码
    log.Info("应用启动")
    log.Debug("调试信息") 
    log.Error("错误信息")
    
    // 发生异常时触发转储
    writers.CrashDump("系统异常")
    
    // 支持信号触发: kill -USR1 <pid>
}
```

### AsyncWriter - 高性能异步日志

实现百万级TPS的异步日志：

```go
package main

import (
    "github.com/xpwu/go-log/log"
    "github.com/langgexyz/go-log-writer/writers"
)

func main() {
    // 启用异步高性能日志
    writers.EnableAsyncLog()
    defer writers.DisableAsyncLog()
    
    // 正常使用，性能自动提升
    for i := 0; i < 1000000; i++ {
        log.Info("高性能日志", i)
    }
    
    // 查看统计信息
    writes, dropped, bytes := writers.GetAsyncStats()
    log.Info("统计: 写入%d, 丢弃%d, 字节%d", writes, dropped, bytes)
}
```

### 组合使用 - 高性能+崩溃转储

同时获得高性能和崩溃转储功能：

```go
package main

import (
    "github.com/xpwu/go-log/log"
    "github.com/langgexyz/go-log-writer/writers"
)

func main() {
    // 同时启用高性能和崩溃日志
    writers.EnableHighPerformanceLog()
    defer writers.DisableHighPerformanceLog()
    
    // 享受百万TPS + 崩溃保护
    log.Info("最佳实践：高性能+安全")
}
```

## 📊 性能对比

| Writer类型 | TPS | 内存使用 | IO方式 | 适用场景 |
|------------|-----|----------|--------|----------|
| **标准同步** | ~10K | 低 | 同步IO | 一般应用 |
| **AsyncWriter** | ~800K | 中等 | 异步批量 | 高并发应用 |
| **CrashWriter** | ~50K | 低 | 按需IO | 调试/监控 |
| **组合模式** | ~700K | 中等 | 混合 | 生产环境 |

## 🛠️ 高级配置

### 自定义AsyncWriter配置

```go
config := writers.AsyncConfig{
    BufferSize: 100000,              // 缓冲区大小
    BatchSize:  2000,                // 批量写入大小  
    FlushTime:  5 * time.Millisecond, // 刷新间隔
}

writers.EnableAsyncLogWithConfig(config)
```

### 自定义CrashWriter配置

```go
// 30秒窗口，输出到stderr
crashWriter := writers.NewCrashWriter(30*time.Second, os.Stderr)
log.SetWriter(crashWriter)

// 手动触发转储
crashWriter.Dump("自定义转储原因")
```

## 🎪 使用场景

### 1. 高并发Web服务

```go
// 处理百万级请求
writers.EnableAsyncLog()

func handleRequest(w http.ResponseWriter, r *http.Request) {
    log.Info("处理请求", r.URL.Path)  // 不会阻塞
    // ... 业务逻辑
}
```

### 2. 微服务调试

```go
// 只在出问题时保存日志
writers.EnableCrashLog()

func businessLogic() error {
    log.Debug("执行业务逻辑") 
    if err := doSomething(); err != nil {
        log.Error("业务失败", err)
        writers.CrashDump("业务异常") // 保存最近10分钟日志
        return err
    }
    return nil
}
```

### 3. 生产环境最佳实践

```go
func main() {
    // 同时启用高性能和崩溃保护
    writers.EnableHighPerformanceLog()
    defer writers.DisableHighPerformanceLog()
    
    // 设置错误自动转储
    defer writers.DumpOnPanic()
    
    // 业务代码...
}
```

## 🔧 信号控制

支持通过系统信号控制：

```bash
# 手动触发崩溃转储
kill -USR1 <pid>

# 切换崩溃日志开关  
kill -USR2 <pid>

# 程序退出时自动转储
kill -TERM <pid>
```

## 🧪 测试

运行测试：

```bash
go test ./...
```

运行基准测试：

```bash
go test -bench=. ./tests
```

## 📁 项目结构

```
go-log-writer/
├── writers/           # 核心Writer实现
│   ├── crash_writer.go   # 崩溃日志Writer
│   └── async_writer.go   # 异步高性能Writer
├── examples/          # 使用示例
├── tests/            # 测试文件
├── cmd/              # 命令行工具
└── README.md         # 项目文档
```

## 🤝 贡献

欢迎提交Issue和Pull Request！

## 📄 许可证

MIT License

## 🙏 致谢

基于 [xpwu/go-log](https://github.com/xpwu/go-log) 构建

---

**🎯 简单一行代码，性能提升百倍！**

