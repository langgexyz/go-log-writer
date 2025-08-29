package tests

import (
	"bytes"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/langgexyz/go-log-writer/writers"
	"github.com/xpwu/go-log/log"
)

func TestAsyncWriter_BasicWrite(t *testing.T) {
	var buf bytes.Buffer
	asyncWriter := writers.NewAsyncWriter(&buf)
	defer asyncWriter.Close()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(asyncWriter)

	// 写入测试消息
	log.Info("test async message")

	// 等待异步写入完成
	time.Sleep(100 * time.Millisecond)

	// 关闭writer确保所有数据都写入
	asyncWriter.Close()

	// 检查输出
	if buf.Len() == 0 {
		t.Error("异步写入未产生输出")
	}
}

func TestAsyncWriter_HighThroughput(t *testing.T) {
	asyncWriter := writers.NewAsyncWriter(io.Discard)
	defer asyncWriter.Close()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(asyncWriter)

	const messages = 10000
	start := time.Now()

	for i := 0; i < messages; i++ {
		log.Info("high throughput test", i)
	}

	duration := time.Since(start)
	tps := float64(messages) / duration.Seconds()

	t.Logf("写入 %d 条消息，耗时 %v，TPS: %.0f", messages, duration, tps)

	// TPS应该远高于同步写入
	if tps < 10000 {
		t.Errorf("异步写入TPS过低: %.0f", tps)
	}
}

func TestAsyncWriter_ConcurrentWrite(t *testing.T) {
	asyncWriter := writers.NewAsyncWriter(io.Discard)
	defer asyncWriter.Close()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(asyncWriter)

	const goroutines = 10
	const messagesPerGoroutine = 1000

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < messagesPerGoroutine; j++ {
				log.Info("concurrent test", id, j)
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)
	totalMessages := goroutines * messagesPerGoroutine
	tps := float64(totalMessages) / duration.Seconds()

	t.Logf("并发写入 %d 条消息，耗时 %v，TPS: %.0f", totalMessages, duration, tps)

	// 验证统计信息
	writes, dropped, bytes := asyncWriter.Stats()
	t.Logf("统计: 写入=%d, 丢弃=%d, 字节=%d", writes, dropped, bytes)

	if writes == 0 {
		t.Error("异步写入统计显示0条消息")
	}
}

func TestAsyncWriter_CustomConfig(t *testing.T) {
	config := writers.AsyncConfig{
		BufferSize: 1000,
		BatchSize:  100,
		FlushTime:  time.Millisecond * 5,
	}

	asyncWriter := writers.NewAsyncWriterWithConfig(io.Discard, config)
	defer asyncWriter.Close()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(asyncWriter)

	// 写入一些消息测试自定义配置
	for i := 0; i < 500; i++ {
		log.Info("custom config test", i)
	}

	// 等待处理完成
	time.Sleep(50 * time.Millisecond)

	writes, _, _ := asyncWriter.Stats()
	if writes == 0 {
		t.Error("自定义配置异步写入未工作")
	}
}

func TestAsyncWriter_Stats(t *testing.T) {
	asyncWriter := writers.NewAsyncWriter(io.Discard)
	defer asyncWriter.Close()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(asyncWriter)

	// 写入已知数量的消息
	const expectedWrites = 100
	for i := 0; i < expectedWrites; i++ {
		log.Info("stats test message", i)
	}

	// 等待处理完成
	time.Sleep(50 * time.Millisecond)

	writes, dropped, bytes := asyncWriter.Stats()

	if writes != expectedWrites {
		t.Errorf("写入统计不匹配: 期望 %d, 实际 %d", expectedWrites, writes)
	}

	if bytes == 0 {
		t.Error("字节统计为0")
	}

	t.Logf("统计信息: 写入=%d, 丢弃=%d, 字节=%d", writes, dropped, bytes)
}

func TestAsyncWriter_BufferOverflow(t *testing.T) {
	// 使用很小的缓冲区测试溢出
	config := writers.AsyncConfig{
		BufferSize: 10, // 很小的缓冲区
		BatchSize:  5,
		FlushTime:  time.Second, // 很长的刷新时间
	}

	asyncWriter := writers.NewAsyncWriterWithConfig(io.Discard, config)
	defer asyncWriter.Close()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(asyncWriter)

	// 快速写入大量消息，应该触发丢弃
	for i := 0; i < 100; i++ {
		log.Info("overflow test", i)
	}

	time.Sleep(10 * time.Millisecond)

	writes, dropped, _ := asyncWriter.Stats()

	t.Logf("溢出测试: 写入=%d, 丢弃=%d", writes, dropped)

	// 应该有一些消息被丢弃
	if dropped == 0 {
		t.Log("警告: 没有消息被丢弃，可能缓冲区大小不够小")
	}
}

func TestGlobalAsyncLog(t *testing.T) {
	// 测试全局函数
	writers.EnableAsyncLog()
	defer writers.DisableAsyncLog()

	// 写入一些消息
	for i := 0; i < 100; i++ {
		log.Info("global async test", i)
	}

	// 等待处理
	time.Sleep(50 * time.Millisecond)

	// 检查统计
	writes, dropped, bytes := writers.GetAsyncStats()
	if writes == 0 {
		t.Error("全局异步日志未工作")
	}

	t.Logf("全局统计: 写入=%d, 丢弃=%d, 字节=%d", writes, dropped, bytes)
}

func TestCombinedWriter(t *testing.T) {
	var buf1, buf2 bytes.Buffer

	combined := writers.NewCombinedWriter(&buf1, &buf2)

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(combined)

	log.Info("combined writer test")

	// 等待可能的异步处理
	time.Sleep(10 * time.Millisecond)

	// 两个writer都应该收到数据
	if buf1.Len() == 0 {
		t.Error("第一个writer未收到数据")
	}
	if buf2.Len() == 0 {
		t.Error("第二个writer未收到数据")
	}
}

func TestHighPerformanceLog(t *testing.T) {
	writers.EnableHighPerformanceLog()
	defer writers.DisableHighPerformanceLog()

	// 写入一些消息
	for i := 0; i < 100; i++ {
		log.Info("high performance test", i)
	}

	// 等待处理
	time.Sleep(100 * time.Millisecond)

	// 检查异步统计
	writes, dropped, bytes := writers.GetAsyncStats()
	if writes == 0 {
		t.Error("高性能模式未工作")
	}

	t.Logf("高性能模式统计: 写入=%d, 丢弃=%d, 字节=%d", writes, dropped, bytes)
}

// 基准测试
func BenchmarkAsyncWriter_Write(b *testing.B) {
	asyncWriter := writers.NewAsyncWriter(io.Discard)
	defer asyncWriter.Close()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(asyncWriter)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log.Info("benchmark message")
	}
}

func BenchmarkAsyncWriter_WriteParallel(b *testing.B) {
	asyncWriter := writers.NewAsyncWriter(io.Discard)
	defer asyncWriter.Close()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(asyncWriter)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			log.Info("parallel benchmark message")
		}
	})
}

func BenchmarkSyncVsAsync(b *testing.B) {
	b.Run("Sync", func(b *testing.B) {
		oldWriter := log.Writer()
		defer log.SetWriter(oldWriter)
		log.SetWriter(io.Discard)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			log.Info("sync benchmark")
		}
	})

	b.Run("Async", func(b *testing.B) {
		asyncWriter := writers.NewAsyncWriter(io.Discard)
		defer asyncWriter.Close()

		oldWriter := log.Writer()
		defer log.SetWriter(oldWriter)
		log.SetWriter(asyncWriter)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			log.Info("async benchmark")
		}
	})
}

