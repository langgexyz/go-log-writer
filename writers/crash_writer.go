// Package writers provides various io.Writer implementations for go-log
package writers

import (
	"container/ring"
	"fmt"
	"os"
	"sync"
	"time"
)

// CrashWriter 崩溃日志写入器
type CrashWriter struct {
	mu      sync.RWMutex
	ring    *ring.Ring
	enabled bool
}

// LogEntry 日志条目
type LogEntry struct {
	data []byte
}

// NewCrashWriter 创建新的崩溃日志写入器
func NewCrashWriter(maxEntries int) *CrashWriter {
	return &CrashWriter{
		ring:    ring.New(maxEntries),
		enabled: true,
	}
}

// Write 实现 io.Writer 接口
func (c *CrashWriter) Write(p []byte) (n int, err error) {
	if !c.enabled {
		return len(p), nil
	}

	c.mu.Lock()

	entry := LogEntry{
		data: make([]byte, len(p)),
	}
	copy(entry.data, p)

	c.ring.Value = entry
	c.ring = c.ring.Next()

	c.mu.Unlock()

	return len(p), nil
}

// Dump 触发崩溃日志转储
func (c *CrashWriter) Dump(reason string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// 生成文件名
	filename := fmt.Sprintf("crash_%s.log", time.Now().Format("20060102_150405"))

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("创建crash日志文件失败: %v", err)
	}
	defer file.Close()

	header := fmt.Sprintf("=== CRASH DUMP: %s (%s, %d条) ===\n",
		reason, time.Now().Format("2006-01-02 15:04:05"), c.ring.Len())
	file.WriteString(header)

	// 直接遍历写入，避免内存复制
	c.ring.Do(func(v interface{}) {
		if v != nil {
			if entry, ok := v.(LogEntry); ok {
				file.Write(entry.data)
			}
		}
	})

	return nil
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
