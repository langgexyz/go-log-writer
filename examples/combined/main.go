package main

import (
	"fmt"
	"os"
	"time"

	"github.com/langgexyz/go-log-writer/writers"
	"github.com/xpwu/go-log/log"
)

func main() {
	fmt.Println("=== 组合模式示例：高性能 + 崩溃保护 ===")

	// 1. 启用高性能组合模式
	writers.EnableHighPerformanceLog()
	defer writers.DisableHighPerformanceLog()

	fmt.Println("⚡ 高性能+崩溃保护模式已启用")

	// 2. 模拟生产环境应用
	simulateProductionApp()

	fmt.Println("\n🎯 组合模式示例完成！")
}

func simulateProductionApp() {
	fmt.Println("\n🏭 模拟生产环境应用...")

	// 应用启动日志
	log.Info("========== 应用启动 ==========")
	log.Info("版本: v1.2.3")
	log.Info("环境: production")
	log.Info("端口: 8080")

	// 模拟配置加载
	loadConfiguration()

	// 模拟数据库连接
	connectDatabase()

	// 模拟服务启动
	startServices()

	// 模拟请求处理
	handleRequests()

	// 模拟异常情况
	simulateError()
}

func loadConfiguration() {
	log.Info("========== 配置加载 ==========")
	log.Debug("读取配置文件: config.yaml")
	log.Debug("解析环境变量")
	log.Info("配置加载完成")

	// 模拟配置项
	configs := []string{
		"数据库连接池大小: 100",
		"缓存过期时间: 3600s",
		"日志级别: INFO",
		"最大并发数: 1000",
	}

	for _, config := range configs {
		log.Debug("配置项:", config)
		time.Sleep(10 * time.Millisecond)
	}
}

func connectDatabase() {
	log.Info("========== 数据库连接 ==========")
	log.Info("连接主数据库...")
	time.Sleep(100 * time.Millisecond)
	log.Info("主数据库连接成功")

	log.Info("连接从数据库...")
	time.Sleep(80 * time.Millisecond)
	log.Info("从数据库连接成功")

	log.Info("初始化连接池...")
	log.Debug("创建100个数据库连接")
	time.Sleep(200 * time.Millisecond)
	log.Info("数据库初始化完成")
}

func startServices() {
	log.Info("========== 服务启动 ==========")

	services := []string{
		"HTTP服务器",
		"gRPC服务器",
		"消息队列消费者",
		"定时任务调度器",
		"监控服务",
	}

	for _, service := range services {
		log.Info(fmt.Sprintf("启动 %s...", service))
		time.Sleep(50 * time.Millisecond)
		log.Info(fmt.Sprintf("%s 启动成功", service))
	}

	log.Info("所有服务启动完成")
}

func handleRequests() {
	log.Info("========== 请求处理 ==========")
	log.Info("开始处理用户请求...")

	// 模拟高并发请求处理
	for i := 1; i <= 100; i++ {
		requestID := fmt.Sprintf("req_%d", i)

		// 创建带请求ID的logger
		logger := log.NewLogger()
		logger.PushPrefix(requestID)

		logger.Info("收到请求")
		logger.Debug("验证用户身份")
		logger.Debug("检查权限")
		logger.Info("执行业务逻辑")

		// 模拟一些警告
		if i%10 == 0 {
			logger.Warning("响应时间较长: 500ms")
		}

		// 模拟偶发错误
		if i%25 == 0 {
			logger.Error("第三方API调用失败，使用缓存数据")
		}

		logger.Info("请求处理完成")

		// 模拟请求处理时间
		time.Sleep(5 * time.Millisecond)
	}

	log.Info("请求处理批次完成")
}

func simulateError() {
	log.Info("========== 异常情况模拟 ==========")

	// 模拟系统警告
	log.Warning("内存使用率: 85%")
	log.Warning("CPU使用率: 90%")
	log.Warning("磁盘空间不足: 95%")

	// 模拟错误升级
	log.Error("数据库连接池耗尽")
	log.Error("Redis连接失败")
	log.Error("消息队列积压: 10000条")

	// 模拟系统崩溃前的情况
	log.Fatal("内存不足，系统即将崩溃")
	log.Fatal("紧急情况：服务不可用")

	fmt.Println("\n💥 模拟系统异常，触发崩溃转储...")

	// 手动触发崩溃转储
	if err := writers.CrashDump("生产环境异常：系统资源耗尽"); err != nil {
		fmt.Printf("崩溃转储失败: %v\n", err)
		os.Exit(1)
	}

	// 显示异步日志统计
	writes, dropped, bytes := writers.GetAsyncStats()
	fmt.Printf("\n📊 异步日志统计:\n")
	fmt.Printf("   写入: %d 条\n", writes)
	fmt.Printf("   丢弃: %d 条\n", dropped)
	fmt.Printf("   字节: %d (%.2f MB)\n", bytes, float64(bytes)/1024/1024)
}

// 演示不同的错误处理方式
func demonstrateCombinedErrorHandling() {
	fmt.Println("\n=== 错误处理演示 ===")

	// 设置panic处理
	defer writers.DumpOnPanic()

	// 模拟业务错误
	if err := criticalBusinessFunction(); err != nil {
		log.Error("关键业务失败:", err)
		writers.DumpOnError(err) // 错误时自动转储
	}

	// 模拟资源清理
	defer func() {
		log.Info("清理资源...")
		writers.CrashDump("应用正常退出")
	}()
}

func criticalBusinessFunction() error {
	log.Info("执行关键业务逻辑")
	log.Debug("验证输入参数")
	log.Debug("调用外部服务")
	log.Warning("外部服务响应慢")
	log.Error("外部服务返回错误")

	return fmt.Errorf("关键业务执行失败：外部依赖不可用")
}

// 性能对比演示
func performanceComparison() {
	fmt.Println("\n=== 性能对比演示 ===")

	const iterations = 10000

	// 1. 标准同步日志
	fmt.Println("测试标准同步日志...")
	start := time.Now()
	for i := 0; i < iterations; i++ {
		log.Info("同步日志测试", i)
	}
	syncTime := time.Since(start)
	syncTPS := float64(iterations) / syncTime.Seconds()

	// 2. 异步日志
	fmt.Println("测试异步日志...")
	writers.EnableAsyncLog()
	start = time.Now()
	for i := 0; i < iterations; i++ {
		log.Info("异步日志测试", i)
	}
	asyncTime := time.Since(start)
	asyncTPS := float64(iterations) / asyncTime.Seconds()
	writers.DisableAsyncLog()

	// 3. 组合模式
	fmt.Println("测试组合模式...")
	writers.EnableHighPerformanceLog()
	start = time.Now()
	for i := 0; i < iterations; i++ {
		log.Info("组合模式测试", i)
	}
	combinedTime := time.Since(start)
	combinedTPS := float64(iterations) / combinedTime.Seconds()
	writers.DisableHighPerformanceLog()

	// 结果对比
	fmt.Printf("\n📊 性能对比结果:\n")
	fmt.Printf("   同步日志: %.0f TPS (%v)\n", syncTPS, syncTime)
	fmt.Printf("   异步日志: %.0f TPS (%v) [%.1fx]\n", asyncTPS, asyncTime, asyncTPS/syncTPS)
	fmt.Printf("   组合模式: %.0f TPS (%v) [%.1fx]\n", combinedTPS, combinedTime, combinedTPS/syncTPS)
}
