package tests

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/langgexyz/go-log-writer/writers"
	"github.com/xpwu/go-log/log"
)

func TestCrashWriter_BasicWrite(t *testing.T) {
	crashWriter := writers.NewCrashWriter(100)

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(crashWriter)

	log.Info("test message 1")
	log.Debug("test message 2")
	log.Error("test message 3")

	// 测试转储功能
	err := crashWriter.Dump("test")
	if err != nil {
		t.Errorf("转储失败: %v", err)
	}

	// 清理生成的文件
	defer func() {
		files, _ := os.ReadDir(".")
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "crash_") && strings.HasSuffix(file.Name(), ".log") {
				os.Remove(file.Name())
			}
		}
	}()
}

func TestCrashWriter_Dump(t *testing.T) {
	crashWriter := writers.NewCrashWriter(50)

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(crashWriter)

	// 写入测试日志
	log.Info("message before dump")
	log.Error("error before dump")

	// 触发转储
	err := crashWriter.Dump("test dump")
	if err != nil {
		t.Errorf("转储失败: %v", err)
	}

	// 清理生成的文件
	defer func() {
		files, _ := os.ReadDir(".")
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "crash_") && strings.HasSuffix(file.Name(), ".log") {
				os.Remove(file.Name())
			}
		}
	}()
}

func TestCrashWriter_TimeWindow(t *testing.T) {
	// 使用很短的时间窗口进行测试
	crashWriter := writers.NewCrashWriter(10)

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(crashWriter)

	// 写入第一条消息
	log.Info("old message")

	// 等待超过时间窗口
	time.Sleep(200 * time.Millisecond)

	// 写入第二条消息
	log.Info("new message")

	// 触发转储
	err := crashWriter.Dump("window test")
	if err != nil {
		t.Errorf("转储失败: %v", err)
	}

	// 清理文件
	defer func() {
		files, _ := os.ReadDir(".")
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "crash_") && strings.HasSuffix(file.Name(), ".log") {
				os.Remove(file.Name())
			}
		}
	}()
}

func TestCrashWriter_EnableDisable(t *testing.T) {
	crashWriter := writers.NewCrashWriter(50)

	// 测试禁用功能
	crashWriter.Disable()

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(crashWriter)

	log.Info("disabled message")

	// 重新启用
	crashWriter.Enable()
	log.Info("enabled message")

	// 转储应该只包含启用后的消息
	err := crashWriter.Dump("enable/disable test")
	if err != nil {
		t.Errorf("转储失败: %v", err)
	}

	// 清理文件
	defer func() {
		files, _ := os.ReadDir(".")
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "crash_") && strings.HasSuffix(file.Name(), ".log") {
				os.Remove(file.Name())
			}
		}
	}()
}

// TestError 测试错误转储
type TestError struct {
	message string
}

func (e *TestError) Error() string {
	return e.message
}

func BenchmarkCrashWriter_Write(b *testing.B) {
	crashWriter := writers.NewCrashWriter(200)

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(crashWriter)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log.Info("benchmark message")
	}
}

func BenchmarkCrashWriter_WriteParallel(b *testing.B) {
	crashWriter := writers.NewCrashWriter(200)

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(crashWriter)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			log.Info("parallel benchmark message")
		}
	})
}

// TestCrashWriter_MemoryUsage 测试内存使用情况
func TestCrashWriter_MemoryUsage(t *testing.T) {
	var m1, m2, m3 runtime.MemStats

	// 记录初始内存
	runtime.GC()
	runtime.ReadMemStats(&m1)

	// 创建CrashWriter
	crashWriter := writers.NewCrashWriter(1000)
	log.SetWriter(crashWriter)

	// 记录创建后内存
	runtime.GC()
	runtime.ReadMemStats(&m2)

	// 写入大量日志
	for i := 0; i < 2000; i++ { // 超过缓冲区大小，测试环形覆盖
		log.Info(fmt.Sprintf("内存测试消息 #%d", i))
	}

	// 记录写入后内存
	runtime.GC()
	runtime.ReadMemStats(&m3)

	initMB := float64(m1.Alloc) / 1024 / 1024
	createMB := float64(m2.Alloc) / 1024 / 1024
	finalMB := float64(m3.Alloc) / 1024 / 1024

	t.Logf("初始内存: %.2f MB", initMB)
	t.Logf("创建后内存: %.2f MB (+%.2f MB)", createMB, createMB-initMB)
	t.Logf("写入2000条后内存: %.2f MB (+%.2f MB)", finalMB, finalMB-initMB)

	// 验证内存增长是可控的 (应该不超过5MB)
	if finalMB-initMB > 5.0 {
		t.Errorf("内存增长过大: %.2f MB", finalMB-initMB)
	}

	// 测试转储不会造成显著内存增长
	var m4 runtime.MemStats
	runtime.ReadMemStats(&m4)

	err := crashWriter.Dump("内存测试")
	if err != nil {
		t.Errorf("转储失败: %v", err)
	}

	runtime.GC()
	var m5 runtime.MemStats
	runtime.ReadMemStats(&m5)

	dumpIncrease := float64(m5.Alloc-m4.Alloc) / 1024 / 1024
	t.Logf("转储内存变化: %.2f MB", dumpIncrease)

	// 清理文件
	defer func() {
		files, _ := os.ReadDir(".")
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "crash_") && strings.HasSuffix(file.Name(), ".log") {
				os.Remove(file.Name())
			}
		}
	}()
}

// TestCrashWriter_MemoryLeak 测试内存泄漏
func TestCrashWriter_MemoryLeak(t *testing.T) {
	var memStats []float64

	for cycle := 0; cycle < 3; cycle++ {
		crashWriter := writers.NewCrashWriter(500)
		log.SetWriter(crashWriter)

		// 写入一些数据
		for i := 0; i < 1000; i++ {
			log.Info(fmt.Sprintf("泄漏测试 #%d", i))
		}

		// 触发转储
		crashWriter.Dump(fmt.Sprintf("循环%d", cycle))

		// 测量内存
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		memStats = append(memStats, float64(m.Alloc)/1024/1024)

		t.Logf("循环 %d 内存: %.2f MB", cycle, memStats[cycle])
	}

	// 检查内存是否稳定（第三次不应该显著高于第一次）
	if memStats[2] > memStats[0]*1.5 {
		t.Errorf("疑似内存泄漏: 从 %.2f MB 增长到 %.2f MB", memStats[0], memStats[2])
	}

	// 清理文件
	defer func() {
		files, _ := os.ReadDir(".")
		for _, file := range files {
			if strings.HasPrefix(file.Name(), "crash_") && strings.HasSuffix(file.Name(), ".log") {
				os.Remove(file.Name())
			}
		}
	}()
}

// BenchmarkCrashWriter_WriteWithAlloc 测试内存分配
func BenchmarkCrashWriter_WriteWithAlloc(b *testing.B) {
	crashWriter := writers.NewCrashWriter(200)

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(crashWriter)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		log.Info("allocation benchmark message")
	}
}
