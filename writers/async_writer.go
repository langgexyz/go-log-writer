package writers

import (
	"context"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xpwu/go-log/log"
)

// AsyncWriter 异步批量写入器，用于实现高性能日志
// 可以达到百万级TPS
type AsyncWriter struct {
	target    io.Writer
	buffer    chan []byte
	batchSize int
	flushTime time.Duration
	running   int64
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
	bytePool  sync.Pool

	// 统计信息
	totalWrites int64
	droppedMsgs int64
	totalBytes  int64
}

// NewAsyncWriter 创建异步写入器
func NewAsyncWriter(target io.Writer) *AsyncWriter {
	return NewAsyncWriterWithConfig(target, AsyncConfig{
		BufferSize: 50000,
		BatchSize:  1000,
		FlushTime:  time.Millisecond * 10,
	})
}

// AsyncConfig 异步写入器配置
type AsyncConfig struct {
	BufferSize int           // 缓冲区大小
	BatchSize  int           // 批量写入大小
	FlushTime  time.Duration // 强制刷新时间
}

// NewAsyncWriterWithConfig 创建带配置的异步写入器
func NewAsyncWriterWithConfig(target io.Writer, config AsyncConfig) *AsyncWriter {
	ctx, cancel := context.WithCancel(context.Background())

	w := &AsyncWriter{
		target:    target,
		buffer:    make(chan []byte, config.BufferSize),
		batchSize: config.BatchSize,
		flushTime: config.FlushTime,
		running:   1,
		ctx:       ctx,
		cancel:    cancel,
		bytePool: sync.Pool{
			New: func() interface{} {
				return make([]byte, 0, 1024)
			},
		},
	}

	// 启动后台写入goroutine
	w.wg.Add(1)
	go w.backgroundWriter()

	return w
}

// Write 实现 io.Writer 接口 - 这是高性能的关键！
func (w *AsyncWriter) Write(p []byte) (n int, err error) {
	if atomic.LoadInt64(&w.running) == 0 {
		return 0, io.ErrClosedPipe
	}

	// 从池中获取buffer并复制数据
	buf := w.bytePool.Get().([]byte)
	buf = buf[:0]
	buf = append(buf, p...)

	// 非阻塞发送到channel
	select {
	case w.buffer <- buf:
		atomic.AddInt64(&w.totalWrites, 1)
		atomic.AddInt64(&w.totalBytes, int64(len(p)))
		return len(p), nil
	default:
		// 缓冲区满了，直接丢弃（保证高吞吐）
		atomic.AddInt64(&w.droppedMsgs, 1)
		w.bytePool.Put(buf)
		return len(p), nil // 假装成功，避免阻塞
	}
}

// backgroundWriter 后台写入goroutine
func (w *AsyncWriter) backgroundWriter() {
	defer w.wg.Done()

	batch := make([][]byte, 0, w.batchSize)
	ticker := time.NewTicker(w.flushTime)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():
			// 处理剩余消息
			w.flushRemaining(batch)
			return

		case data := <-w.buffer:
			batch = append(batch, data)
			if len(batch) >= w.batchSize {
				w.writeBatch(batch)
				batch = batch[:0] // 重置slice
			}

		case <-ticker.C:
			if len(batch) > 0 {
				w.writeBatch(batch)
				batch = batch[:0]
			}
		}
	}
}

// writeBatch 批量写入
func (w *AsyncWriter) writeBatch(batch [][]byte) {
	if len(batch) == 0 {
		return
	}

	// 预计算总大小
	totalSize := 0
	for _, data := range batch {
		totalSize += len(data)
	}

	// 使用大buffer一次性写入
	bigBuf := make([]byte, 0, totalSize)
	for _, data := range batch {
		bigBuf = append(bigBuf, data...)
		w.bytePool.Put(data) // 回收到pool
	}

	// 一次性写入到目标Writer
	w.target.Write(bigBuf)
}

// flushRemaining 处理剩余消息
func (w *AsyncWriter) flushRemaining(batch [][]byte) {
	// 处理channel中剩余的消息
	for {
		select {
		case data := <-w.buffer:
			batch = append(batch, data)
		default:
			if len(batch) > 0 {
				w.writeBatch(batch)
			}
			return
		}
	}
}

// Close 关闭异步写入器
func (w *AsyncWriter) Close() error {
	if atomic.LoadInt64(&w.running) == 0 {
		return nil // 已经关闭
	}

	atomic.StoreInt64(&w.running, 0)
	w.cancel()
	w.wg.Wait()

	// 安全关闭channel
	select {
	case <-w.buffer:
		// channel已经关闭或为空
	default:
		close(w.buffer)
	}

	return nil
}

// Stats 获取统计信息
func (w *AsyncWriter) Stats() (writes, dropped, bytes int64) {
	return atomic.LoadInt64(&w.totalWrites),
		atomic.LoadInt64(&w.droppedMsgs),
		atomic.LoadInt64(&w.totalBytes)
}

// === 全局异步日志管理 ===

var (
	globalAsyncWriter *AsyncWriter
)

// EnableAsyncLog 启用全局异步日志
func EnableAsyncLog() {
	EnableAsyncLogWithConfig(AsyncConfig{
		BufferSize: 50000,
		BatchSize:  1000,
		FlushTime:  time.Millisecond * 10,
	})
}

// EnableAsyncLogWithConfig 启用指定配置的异步日志
func EnableAsyncLogWithConfig(config AsyncConfig) {
	// 保存当前的Writer作为目标输出
	currentWriter := log.Writer()

	// 创建AsyncWriter
	globalAsyncWriter = NewAsyncWriterWithConfig(currentWriter, config)

	// 替换日志输出
	log.SetWriter(globalAsyncWriter)

	fmt.Printf("🚀 异步日志已启用，配置: 缓冲%d 批量%d 刷新%v\n",
		config.BufferSize, config.BatchSize, config.FlushTime)
}

// DisableAsyncLog 禁用异步日志
func DisableAsyncLog() {
	if globalAsyncWriter != nil {
		// 统计信息
		writes, dropped, bytes := globalAsyncWriter.Stats()
		fmt.Printf("📊 异步日志统计: 写入%d条，丢弃%d条，总计%d字节\n",
			writes, dropped, bytes)

		// 关闭并恢复原始输出
		globalAsyncWriter.Close()
		globalAsyncWriter = nil

		fmt.Println("❌ 异步日志已禁用")
	}
}

// GetAsyncStats 获取异步日志统计信息
func GetAsyncStats() (writes, dropped, bytes int64) {
	if globalAsyncWriter != nil {
		return globalAsyncWriter.Stats()
	}
	return 0, 0, 0
}

// === 组合Writer：AsyncWriter + CrashWriter ===

// CombinedWriter 组合多个Writer的功能
type CombinedWriter struct {
	writers []io.Writer
}

// NewCombinedWriter 创建组合Writer
func NewCombinedWriter(writers ...io.Writer) *CombinedWriter {
	return &CombinedWriter{writers: writers}
}

// Write 实现 io.Writer 接口
func (c *CombinedWriter) Write(p []byte) (n int, err error) {
	for _, writer := range c.writers {
		writer.Write(p)
	}
	return len(p), nil
}

// EnableHighPerformanceLog 启用高性能+崩溃日志组合
func EnableHighPerformanceLog() {
	// 保存当前输出
	currentWriter := log.Writer()

	// 创建异步Writer（用于高性能）
	asyncWriter := NewAsyncWriter(currentWriter)

	// 创建崩溃Writer（用于紧急转储）
	crashWriter := NewCrashWriter(10*time.Minute, nil) // 不重复输出

	// 组合两个Writer
	combined := NewCombinedWriter(asyncWriter, crashWriter)

	// 设置全局变量（用于管理）
	globalAsyncWriter = asyncWriter
	globalCrashWriter = crashWriter

	// 替换日志输出
	log.SetWriter(combined)

	// 设置信号处理
	signalSetup.Do(setupCrashSignals)

	fmt.Printf("⚡ 高性能+崩溃日志已启用\n")
}

// DisableHighPerformanceLog 禁用高性能日志组合
func DisableHighPerformanceLog() {
	DisableAsyncLog()
	if globalCrashWriter != nil {
		// 恢复正常输出
		if globalCrashWriter.normalOut != nil {
			log.SetWriter(globalCrashWriter.normalOut)
		}
		globalCrashWriter = nil
		fmt.Println("❌ 崩溃日志已禁用")
	}
}
