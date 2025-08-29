# go-log-writer

🚀 **高性能日志扩展库** - 为 [go-log](https://github.com/xpwu/go-log) 提供高性能Writer实现

## ✨ 特性

- 🔥 **AsyncWriter**: 异步批量写入，支持高并发
- 💾 **CrashWriter**: 崩溃日志转储，内存缓冲按需保存
- ⚡ **零侵入**: 完全兼容go-log，直接替换Writer
- 🛡️ **生产就绪**: 背压控制、优雅关闭、数据不丢失

## 📦 安装

```bash
go get github.com/langgexyz/go-log-writer
```

## 🎯 快速开始

### AsyncWriter - 高性能异步日志

```go
package main

import (
    "github.com/xpwu/go-log/log"
    "github.com/langgexyz/go-log-writer/writers"
)

func main() {
    // 创建异步写入器
    asyncWriter := writers.NewAsyncWriter(log.Writer())
    defer asyncWriter.Close()
    
    // 设置为日志输出
    log.SetWriter(asyncWriter)
    
    // 正常使用，性能自动提升
    for i := 0; i < 100000; i++ {
        log.Info("高性能日志", i)
    }
}
```

### CrashWriter - 崩溃日志

内存缓冲，只在需要时保存日志：

```go
package main

import (
    "time"
    "github.com/xpwu/go-log/log"
    "github.com/langgexyz/go-log-writer/writers"
)

func main() {
    // 创建崩溃写入器：保存1000条日志
    crashWriter := writers.NewCrashWriter(1000)
    log.SetWriter(crashWriter)
    
    // 正常日志（只在内存中）
    log.Info("应用启动")
    log.Error("发生错误")
    
    // 手动触发转储
    crashWriter.Dump("系统异常")
}
```

## 🛠️ 高级配置

### 自定义AsyncWriter

```go
config := writers.AsyncConfig{
    BufferSize:           50000,                    // 缓冲区大小
    BatchSize:            1000,                     // 批量写入大小  
    FlushTime:            10 * time.Millisecond,    // 刷新间隔
    BackpressureStrategy: writers.DefaultBlockWriteStrategy, // 背压策略
    MaxBufferSize:        200000,                   // 最大缓冲区
}

asyncWriter := writers.NewAsyncWriterWithConfig(log.Writer(), config)
defer asyncWriter.Close()
log.SetWriter(asyncWriter)
```

### 背压策略

```go
// 阻塞写入（推荐，确保数据不丢失）
writers.DefaultBlockWriteStrategy

// 动态扩容（内存可能增长）
writers.DefaultExpandBufferStrategy

// 返回错误（让调用者处理）
writers.DefaultReturnErrorStrategy
```

## 🎪 使用场景

### 高并发Web服务

```go
func main() {
    asyncWriter := writers.NewAsyncWriter(log.Writer())
    defer asyncWriter.Close()
    log.SetWriter(asyncWriter)
    
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        log.Info("处理请求", r.URL.Path)  // 不会阻塞
        // 业务逻辑...
    })
    
    http.ListenAndServe(":8080", nil)
}
```

### 调试和监控

```go
func main() {
    // 缓冲最近5000条日志
    crashWriter := writers.NewCrashWriter(5000)
    log.SetWriter(crashWriter)
    
    defer func() {
        if r := recover(); r != nil {
            crashWriter.Dump("程序panic")
            panic(r)
        }
    }()
    
    // 业务逻辑...
    if err := businessLogic(); err != nil {
        crashWriter.Dump("业务异常")
    }
}
```

### 组合使用

```go
func main() {
    // 高性能 + 崩溃保护
    asyncWriter := writers.NewAsyncWriter(log.Writer())
    defer asyncWriter.Close()
    
    crashWriter := writers.NewCrashWriter(2000)
    log.SetWriter(crashWriter)
    
    // 享受高性能和崩溃保护
    log.Info("最佳实践")
}
```

## 🧪 测试

```bash
# 运行测试
go test ./tests/...

# 运行基准测试
go test -bench=. ./tests/

# 运行演示
go run examples/async/main.go
go run examples/crash/main.go
```

## 📁 项目结构

```
go-log-writer/
├── writers/              # 核心Writer实现
│   ├── async_writer.go   # 异步高性能Writer
│   └── crash_writer.go   # 崩溃日志Writer
├── examples/             # 使用示例
├── tests/               # 测试文件
└── cmd/demo/            # 演示工具
```

## 🤝 贡献

欢迎提交Issue和Pull Request！

## 📄 许可证

MIT License

## 🙏 致谢

基于 [xpwu/go-log](https://github.com/xpwu/go-log) 构建

---

**🎯 简单直接，高性能日志解决方案**