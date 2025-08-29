package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/langgexyz/go-log-writer/writers"
	"github.com/xpwu/go-log/log"
)

func main() {
	var (
		mode       = flag.String("mode", "crash", "运行模式: crash, async, combined")
		messages   = flag.Int("messages", 1000, "消息数量")
		concurrent = flag.Int("concurrent", 1, "并发goroutine数量")
		duration   = flag.Duration("duration", 0, "运行时长（优先于消息数量）")
	)
	flag.Parse()

	fmt.Printf("=== go-log-writer 演示工具 ===\n")
	fmt.Printf("模式: %s\n", *mode)
	fmt.Printf("消息数量: %d\n", *messages)
	fmt.Printf("并发数: %d\n", *concurrent)
	if *duration > 0 {
		fmt.Printf("运行时长: %v\n", *duration)
	}
	fmt.Println()

	switch *mode {
	case "crash":
		runCrashDemo(*messages, *concurrent, *duration)
	case "async":
		runAsyncDemo(*messages, *concurrent, *duration)
	case "combined":
		runCombinedDemo(*messages, *concurrent, *duration)
	case "benchmark":
		runBenchmark()
	default:
		fmt.Printf("未知模式: %s\n", *mode)
		flag.Usage()
		os.Exit(1)
	}
}

func runCrashDemo(messages int, concurrent int, duration time.Duration) {
	fmt.Println("🔍 启动CrashWriter演示...")

	// 启用崩溃日志
	writers.EnableCrashLog()
	defer writers.DisableCrashLog()

	// 运行日志生成
	if duration > 0 {
		runForDuration(duration, concurrent)
	} else {
		runForMessages(messages, concurrent)
	}

	fmt.Println("\n💥 触发崩溃转储...")
	if err := writers.CrashDump("演示完成"); err != nil {
		fmt.Printf("转储失败: %v\n", err)
	}
}

func runAsyncDemo(messages int, concurrent int, duration time.Duration) {
	fmt.Println("🚀 启动AsyncWriter演示...")

	// 启用异步日志
	writers.EnableAsyncLog()
	defer writers.DisableAsyncLog()

	start := time.Now()

	// 运行日志生成
	if duration > 0 {
		runForDuration(duration, concurrent)
	} else {
		runForMessages(messages, concurrent)
	}

	elapsed := time.Since(start)

	// 显示统计信息
	writes, dropped, bytes := writers.GetAsyncStats()
	tps := float64(writes) / elapsed.Seconds()

	fmt.Printf("\n📊 AsyncWriter 统计:\n")
	fmt.Printf("   耗时: %v\n", elapsed)
	fmt.Printf("   写入: %d 条消息\n", writes)
	fmt.Printf("   丢弃: %d 条消息\n", dropped)
	fmt.Printf("   字节: %d (%.2f MB)\n", bytes, float64(bytes)/1024/1024)
	fmt.Printf("   TPS: %.0f ops/sec\n", tps)
}

func runCombinedDemo(messages int, concurrent int, duration time.Duration) {
	fmt.Println("⚡ 启动高性能+崩溃保护演示...")

	// 启用组合模式
	writers.EnableHighPerformanceLog()
	defer writers.DisableHighPerformanceLog()

	start := time.Now()

	// 运行日志生成
	if duration > 0 {
		runForDuration(duration, concurrent)
	} else {
		runForMessages(messages, concurrent)
	}

	elapsed := time.Since(start)

	// 显示统计信息
	writes, dropped, bytes := writers.GetAsyncStats()
	tps := float64(writes) / elapsed.Seconds()

	fmt.Printf("\n📊 组合模式统计:\n")
	fmt.Printf("   耗时: %v\n", elapsed)
	fmt.Printf("   TPS: %.0f ops/sec\n", tps)
	fmt.Printf("   写入: %d 条\n", writes)
	fmt.Printf("   丢弃: %d 条\n", dropped)
	fmt.Printf("   字节: %.2f MB\n", float64(bytes)/1024/1024)

	fmt.Println("\n💾 触发最终转储...")
	if err := writers.CrashDump("组合演示完成"); err != nil {
		fmt.Printf("转储失败: %v\n", err)
	}
}

func runForMessages(messages int, concurrent int) {
	if concurrent == 1 {
		// 单线程
		for i := 0; i < messages; i++ {
			log.Info("演示消息", i)
			if i%100 == 0 {
				log.Debug("进度", i, "/", messages)
			}
			if i%1000 == 0 && i > 0 {
				log.Warning("已处理", i, "条消息")
			}
		}
	} else {
		// 多线程
		done := make(chan struct{})
		messagesPerGoroutine := messages / concurrent

		for g := 0; g < concurrent; g++ {
			go func(goroutineID int) {
				defer func() { done <- struct{}{} }()

				for i := 0; i < messagesPerGoroutine; i++ {
					log.Info("Worker", goroutineID, "消息", i)
					if i%100 == 0 {
						log.Debug("Worker", goroutineID, "进度", i)
					}
				}
			}(g)
		}

		// 等待所有goroutine完成
		for g := 0; g < concurrent; g++ {
			<-done
		}
	}
}

func runForDuration(duration time.Duration, concurrent int) {
	done := make(chan struct{})

	if concurrent == 1 {
		// 单线程
		go func() {
			defer func() { done <- struct{}{} }()

			start := time.Now()
			count := 0
			for time.Since(start) < duration {
				log.Info("时长测试消息", count)
				count++
				if count%1000 == 0 {
					log.Warning("已运行", time.Since(start), "生成", count, "条消息")
				}
			}
		}()
	} else {
		// 多线程
		for g := 0; g < concurrent; g++ {
			go func(goroutineID int) {
				defer func() { done <- struct{}{} }()

				start := time.Now()
				count := 0
				for time.Since(start) < duration {
					log.Info("Worker", goroutineID, "消息", count)
					count++
				}
			}(g)
		}
	}

	// 等待完成
	if concurrent == 1 {
		<-done
	} else {
		for g := 0; g < concurrent; g++ {
			<-done
		}
	}
}

func runBenchmark() {
	fmt.Println("🏁 运行性能基准测试...")

	const testMessages = 10000

	tests := []struct {
		name    string
		setup   func()
		cleanup func()
	}{
		{
			name: "标准同步日志",
			setup: func() {
				// 使用默认设置
			},
			cleanup: func() {},
		},
		{
			name: "异步日志",
			setup: func() {
				writers.EnableAsyncLog()
			},
			cleanup: func() {
				writers.DisableAsyncLog()
			},
		},
		{
			name: "崩溃日志",
			setup: func() {
				writers.EnableCrashLog()
			},
			cleanup: func() {
				writers.DisableCrashLog()
			},
		},
		{
			name: "高性能组合",
			setup: func() {
				writers.EnableHighPerformanceLog()
			},
			cleanup: func() {
				writers.DisableHighPerformanceLog()
			},
		},
	}

	fmt.Printf("测试消息数量: %d\n\n", testMessages)

	for _, test := range tests {
		fmt.Printf("测试: %s\n", test.name)

		test.setup()

		start := time.Now()
		for i := 0; i < testMessages; i++ {
			log.Info("基准测试消息", i)
		}

		// 等待异步处理完成
		time.Sleep(100 * time.Millisecond)

		elapsed := time.Since(start)
		tps := float64(testMessages) / elapsed.Seconds()

		fmt.Printf("   耗时: %v\n", elapsed)
		fmt.Printf("   TPS: %.0f ops/sec\n", tps)

		test.cleanup()
		fmt.Println()
	}
}
