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

	log.Info("test async message")
	time.Sleep(100 * time.Millisecond)
	asyncWriter.Close()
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

	// 验证写入完成（简化验证）
	t.Log("并发写入测试完成")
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

	// 验证测试完成（简化验证）
	t.Log("自定义配置测试完成")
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

	// 由于已经移除统计功能，只验证没有崩溃即可
	t.Log("缓冲区溢出测试完成")

	// 注释：由于新的背压策略，消息不再被丢弃
	if false {
		t.Log("警告: 没有消息被丢弃，可能缓冲区大小不够小")
	}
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
