// Package writers provides various io.Writer implementations for go-log
package writers

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/xpwu/go-log/log"
)

// CrashWriter 崩溃日志写入器
// 在内存中保存指定时间窗口的日志，只有在触发时才写入文件
type CrashWriter struct {
	mu         sync.RWMutex
	entries    []LogEntry
	maxEntries int
	writePos   int
	full       bool
	windowTime time.Duration
	normalOut  io.Writer // 正常输出目标
	enabled    bool
}

// LogEntry 日志条目
type LogEntry struct {
	timestamp time.Time
	data      []byte
}

// NewCrashWriter 创建新的崩溃日志写入器
func NewCrashWriter(windowTime time.Duration, normalOut io.Writer) *CrashWriter {
	// 估算条目数：假设每秒50条日志
	maxEntries := int(windowTime.Seconds()) * 50
	if maxEntries < 1000 {
		maxEntries = 1000 // 最少保存1000条
	}

	return &CrashWriter{
		entries:    make([]LogEntry, maxEntries),
		maxEntries: maxEntries,
		windowTime: windowTime,
		normalOut:  normalOut,
		enabled:    true,
	}
}

// Write 实现 io.Writer 接口，被 go-log 调用
func (c *CrashWriter) Write(p []byte) (n int, err error) {
	if !c.enabled {
		if c.normalOut != nil {
			return c.normalOut.Write(p)
		}
		return len(p), nil
	}

	c.mu.Lock()

	// 保存到环形缓冲区
	entry := LogEntry{
		timestamp: time.Now(),
		data:      make([]byte, len(p)),
	}
	copy(entry.data, p)

	c.entries[c.writePos] = entry
	c.writePos = (c.writePos + 1) % c.maxEntries
	if c.writePos == 0 {
		c.full = true
	}

	c.mu.Unlock()

	// 同时写入到正常输出
	if c.normalOut != nil {
		c.normalOut.Write(p)
	}

	return len(p), nil
}

// Dump 触发崩溃日志转储
func (c *CrashWriter) Dump(reason string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 生成文件名
	filename := fmt.Sprintf("crash_%s.log",
		time.Now().Format("20060102_150405"))

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建crash日志文件失败: %v", err)
	}
	defer file.Close()

	// 写入文件头
	header := fmt.Sprintf(`=== GO-LOG CRASH DUMP ===
时间: %s
原因: %s
窗口: %v
============================

`, time.Now().Format("2006-01-02 15:04:05"), reason, c.windowTime)

	file.WriteString(header)

	// 获取并写入日志条目
	entries := c.getRecentEntries()
	if len(entries) == 0 {
		file.WriteString("(无日志记录)\n")
	} else {
		for _, entry := range entries {
			// 直接写入原始日志内容（已包含时间戳和格式）
			file.Write(entry.data)
		}
	}

	// 写入文件尾
	footer := fmt.Sprintf(`
============================
转储统计: 共 %d 条日志
时间范围: %s
============================
`, len(entries), c.getTimeRange(entries))

	file.WriteString(footer)

	fmt.Printf("💾 崩溃日志已保存: %s (包含 %d 条记录)\n", filename, len(entries))
	return nil
}

// getRecentEntries 获取时间窗口内的日志条目
func (c *CrashWriter) getRecentEntries() []LogEntry {
	cutoff := time.Now().Add(-c.windowTime)
	var result []LogEntry

	// 确定遍历范围和起始位置
	total := c.writePos
	start := 0
	if c.full {
		total = c.maxEntries
		start = c.writePos // 从最老的条目开始
	}

	// 按时间顺序收集条目
	for i := 0; i < total; i++ {
		idx := (start + i) % c.maxEntries
		entry := c.entries[idx]

		// 只收集在时间窗口内的条目
		if !entry.timestamp.IsZero() && entry.timestamp.After(cutoff) {
			result = append(result, entry)
		}
	}

	return result
}

// getTimeRange 获取时间范围字符串
func (c *CrashWriter) getTimeRange(entries []LogEntry) string {
	if len(entries) == 0 {
		return "无"
	}

	start := entries[0].timestamp
	end := entries[len(entries)-1].timestamp

	return fmt.Sprintf("%s 至 %s",
		start.Format("15:04:05"),
		end.Format("15:04:05"))
}

// Enable 启用crash日志功能
func (c *CrashWriter) Enable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = true
}

// Disable 禁用crash日志功能
func (c *CrashWriter) Disable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = false
}

// SetNormalWriter 设置正常输出目标
func (c *CrashWriter) SetNormalWriter(writer io.Writer) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.normalOut = writer
}

// === 全局崩溃日志管理 ===

var (
	globalCrashWriter *CrashWriter
	signalSetup       sync.Once
)

// EnableCrashLog 启用全局崩溃日志（10分钟窗口）
func EnableCrashLog() {
	EnableCrashLogWithWindow(10 * time.Minute)
}

// EnableCrashLogWithWindow 启用指定时间窗口的崩溃日志
func EnableCrashLogWithWindow(windowTime time.Duration) {
	// 保存当前的Writer作为正常输出
	currentWriter := log.Writer()

	// 创建CrashWriter
	globalCrashWriter = NewCrashWriter(windowTime, currentWriter)

	// 替换日志输出
	log.SetWriter(globalCrashWriter)

	// 设置信号处理（只设置一次）
	signalSetup.Do(setupCrashSignals)

	fmt.Printf("✅ 崩溃日志已启用，窗口时间: %v\n", windowTime)
}

// DisableCrashLog 禁用崩溃日志，恢复正常输出
func DisableCrashLog() {
	if globalCrashWriter != nil {
		// 恢复正常输出
		if globalCrashWriter.normalOut != nil {
			log.SetWriter(globalCrashWriter.normalOut)
		}
		globalCrashWriter = nil
		fmt.Println("❌ 崩溃日志已禁用")
	}
}

// CrashDump 手动触发崩溃日志转储
func CrashDump(reason string) error {
	if globalCrashWriter == nil {
		return fmt.Errorf("崩溃日志未启用，请先调用 EnableCrashLog()")
	}
	return globalCrashWriter.Dump(reason)
}

// setupCrashSignals 设置崩溃信号处理
func setupCrashSignals() {
	c := make(chan os.Signal, 1)
	signal.Notify(c,
		syscall.SIGTERM, // 终止信号
		syscall.SIGINT,  // Ctrl+C
		syscall.SIGUSR1, // 用户信号1（手动触发）
		syscall.SIGUSR2, // 用户信号2（切换开关）
	)

	go func() {
		for sig := range c {
			switch sig {
			case syscall.SIGUSR1:
				// 手动触发转储: kill -USR1 <pid>
				fmt.Println("🔧 收到USR1信号，手动触发崩溃转储...")
				if err := CrashDump("手动触发转储"); err != nil {
					fmt.Printf("转储失败: %v\n", err)
				}

			case syscall.SIGUSR2:
				// 切换崩溃日志开关: kill -USR2 <pid>
				if globalCrashWriter != nil {
					if globalCrashWriter.enabled {
						globalCrashWriter.Disable()
						fmt.Println("🔕 崩溃日志功能已暂停")
					} else {
						globalCrashWriter.Enable()
						fmt.Println("🔔 崩溃日志功能已恢复")
					}
				}

			default:
				// 程序退出时自动转储
				fmt.Printf("💀 收到退出信号 %v，触发最终崩溃转储...\n", sig)
				if err := CrashDump(fmt.Sprintf("程序退出: %v", sig)); err != nil {
					fmt.Printf("最终转储失败: %v\n", err)
				}
				os.Exit(1)
			}
		}
	}()
}

// === 便利函数 ===

// DumpOnError 当发生错误时触发转储
func DumpOnError(err error) {
	if err != nil {
		CrashDump(fmt.Sprintf("错误发生: %v", err))
	}
}

// DumpOnPanic 在defer中使用，当panic时触发转储
func DumpOnPanic() {
	if r := recover(); r != nil {
		CrashDump(fmt.Sprintf("Panic发生: %v", r))
		panic(r) // 重新抛出panic
	}
}

