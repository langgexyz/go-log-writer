package tests

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/langgexyz/go-log-writer/writers"
	"github.com/xpwu/go-log/log"
)

func TestCrashWriter_BasicWrite(t *testing.T) {
	var buf bytes.Buffer
	crashWriter := writers.NewCrashWriter(30*time.Second, &buf)

	// 保存原始Writer
	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)

	// 设置CrashWriter
	log.SetWriter(crashWriter)

	// 写入一些测试日志
	log.Info("test message 1")
	log.Debug("test message 2")
	log.Error("test message 3")

	// 检查正常输出是否工作
	output := buf.String()
	if !strings.Contains(output, "test message 1") {
		t.Error("正常输出未包含预期内容")
	}
}

func TestCrashWriter_Dump(t *testing.T) {
	crashWriter := writers.NewCrashWriter(30*time.Second, nil)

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
	crashWriter := writers.NewCrashWriter(100*time.Millisecond, nil)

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
	crashWriter := writers.NewCrashWriter(30*time.Second, nil)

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

func TestGlobalCrashLog(t *testing.T) {
	writers.EnableCrashLog()
	defer writers.DisableCrashLog()

	log.Info("global test message")

	err := writers.CrashDump("global test")
	if err != nil {
		t.Errorf("全局转储失败: %v", err)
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

func TestDumpOnError(t *testing.T) {
	writers.EnableCrashLog()
	defer writers.DisableCrashLog()

	log.Info("before error")

	// 测试错误转储
	testErr := &TestError{"test error"}
	writers.DumpOnError(testErr)

	// 检查是否生成了文件
	files, _ := os.ReadDir(".")
	found := false
	for _, file := range files {
		if strings.HasPrefix(file.Name(), "crash_") && strings.HasSuffix(file.Name(), ".log") {
			found = true
			os.Remove(file.Name())
		}
	}

	if !found {
		t.Error("错误转储未生成文件")
	}
}

func BenchmarkCrashWriter_Write(b *testing.B) {
	crashWriter := writers.NewCrashWriter(5*time.Minute, nil)

	oldWriter := log.Writer()
	defer log.SetWriter(oldWriter)
	log.SetWriter(crashWriter)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		log.Info("benchmark message")
	}
}

func BenchmarkCrashWriter_WriteParallel(b *testing.B) {
	crashWriter := writers.NewCrashWriter(5*time.Minute, nil)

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
