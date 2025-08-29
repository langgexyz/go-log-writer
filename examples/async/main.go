package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/langgexyz/go-log-writer/writers"
	"github.com/xpwu/go-log/log"
)

func main() {
	fmt.Println("=== AsyncWriter 高性能示例 ===")

	// 1. 创建异步日志写入器
	asyncWriter := writers.NewAsyncWriter(log.Writer())
	defer asyncWriter.Close()

	// 设置为日志输出
	log.SetWriter(asyncWriter)

	fmt.Println("🚀 异步日志已启用，开始性能测试...")

	// 2. 性能测试：单线程
	singleThreadTest()

	// 3. 性能测试：多线程
	multiThreadTest()

	// 4. 自定义配置测试
	customConfigTest()

	// 5. 显示统计信息
	showStats()
}

func singleThreadTest() {
	fmt.Println("\n📊 单线程性能测试...")

	const iterations = 100000
	start := time.Now()

	for i := 0; i < iterations; i++ {
		log.Info(fmt.Sprintf("单线程测试消息 #%d", i))
	}

	duration := time.Since(start)
	tps := float64(iterations) / duration.Seconds()

	fmt.Printf("   消息数量: %d\n", iterations)
	fmt.Printf("   耗时: %v\n", duration)
	fmt.Printf("   TPS: %.0f ops/sec\n", tps)
}

func multiThreadTest() {
	fmt.Println("\n🔀 多线程性能测试...")

	const goroutines = 8
	const iterations = 50000 // 每个goroutine发送5万条

	var wg sync.WaitGroup
	start := time.Now()

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				log.Info(fmt.Sprintf("Worker-%d 消息 #%d", workerID, j))
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(start)
	totalMessages := goroutines * iterations
	tps := float64(totalMessages) / duration.Seconds()

	fmt.Printf("   协程数: %d\n", goroutines)
	fmt.Printf("   总消息数: %d\n", totalMessages)
	fmt.Printf("   耗时: %v\n", duration)
	fmt.Printf("   TPS: %.0f ops/sec\n", tps)
}

func customConfigTest() {
	fmt.Println("\n⚙️  自定义配置测试...")

	// 使用自定义配置创建AsyncWriter
	config := writers.AsyncConfig{
		BufferSize:           100000,               // 更大缓冲区
		BatchSize:            2000,                 // 更大批量
		FlushTime:            5 * time.Millisecond, // 更快刷新
		BackpressureStrategy: writers.DefaultBlockWriteStrategy,
		MaxBufferSize:        200000,
	}

	asyncWriter := writers.NewAsyncWriterWithConfig(log.Writer(), config)
	defer asyncWriter.Close()

	// 设置为日志输出
	originalWriter := log.Writer()
	log.SetWriter(asyncWriter)
	defer log.SetWriter(originalWriter)

	// 测试自定义配置性能
	const iterations = 50000
	start := time.Now()

	for i := 0; i < iterations; i++ {
		log.Info(fmt.Sprintf("自定义配置测试 #%d", i))
		if i%1000 == 0 {
			log.Warning(fmt.Sprintf("进度: %d/%d", i, iterations))
		}
	}

	duration := time.Since(start)
	tps := float64(iterations) / duration.Seconds()

	fmt.Printf("   自定义配置TPS: %.0f ops/sec\n", tps)
}

func showStats() {
	fmt.Println("\n📈 异步日志演示完成")
}

// 模拟真实业务场景
func simulateRealWorldScenario() {
	fmt.Println("\n🌍 真实业务场景模拟...")

	// 创建异步写入器
	asyncWriter := writers.NewAsyncWriter(log.Writer())
	defer asyncWriter.Close()

	// 设置为日志输出
	originalWriter := log.Writer()
	log.SetWriter(asyncWriter)
	defer log.SetWriter(originalWriter)

	// 模拟Web服务器处理请求
	var wg sync.WaitGroup

	// 启动多个worker模拟并发请求
	for workerID := 0; workerID < 10; workerID++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			simulateWorker(id)
		}(workerID)
	}

	wg.Wait()
	fmt.Println("✅ 业务场景模拟完成")
}

func simulateWorker(workerID int) {
	logger := log.NewLogger()
	logger.PushPrefix(fmt.Sprintf("Worker-%d", workerID))

	for i := 0; i < 1000; i++ {
		// 模拟请求处理
		logger.Info(fmt.Sprintf("处理请求 #%d", i))

		// 模拟一些业务逻辑日志
		if i%10 == 0 {
			logger.Debug(fmt.Sprintf("调试信息: 处理第 %d 个请求", i))
		}

		if i%50 == 0 {
			logger.Warning("内存使用率较高")
		}

		if i%100 == 0 {
			logger.Error("数据库连接缓慢")
		}

		// 模拟请求处理时间
		time.Sleep(time.Microsecond * 100)
	}
}
