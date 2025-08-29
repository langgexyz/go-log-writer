package main

import (
	"fmt"
	"os"
	"time"

	"github.com/langgexyz/go-log-writer/writers"
	"github.com/xpwu/go-log/log"
)

func main() {
	fmt.Println("=== CrashWriter 示例 ===")

	// 1. 启用崩溃日志
	writers.EnableCrashLog()
	defer writers.DisableCrashLog()

	fmt.Println("✅ 崩溃日志已启用，开始记录...")

	// 2. 正常业务日志（平时不写文件，只在内存中）
	log.Info("应用启动成功")
	log.Debug("加载配置文件")
	log.Info("连接数据库")

	// 3. 模拟一些业务流程
	for i := 1; i <= 10; i++ {
		log.Info(fmt.Sprintf("处理任务 #%d", i))

		if i%3 == 0 {
			log.Warning(fmt.Sprintf("任务 #%d 处理较慢", i))
		}

		if i%5 == 0 {
			log.Error(fmt.Sprintf("任务 #%d 执行失败", i))
		}

		time.Sleep(100 * time.Millisecond)
	}

	// 4. 使用Logger对象（带前缀）
	logger := log.NewLogger()
	logger.PushPrefix("订单服务")
	logger.Info("开始处理订单")
	logger.PushPrefix("支付模块")
	logger.Warning("支付接口响应慢")
	logger.Error("支付失败，需要重试")
	logger.PopPrefix()
	logger.Info("订单处理完成")

	// 5. 模拟系统异常
	log.Error("数据库连接中断")
	log.Error("重试3次仍然失败")
	log.Fatal("系统无法继续运行")

	fmt.Println("\n💥 模拟系统崩溃，触发日志转储...")

	// 6. 手动触发崩溃转储
	if err := writers.CrashDump("示例：模拟系统崩溃"); err != nil {
		fmt.Printf("转储失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n🎯 示例完成！")
	fmt.Println("💡 提示:")
	fmt.Println("   - 查看生成的 crash_*.log 文件")
	fmt.Println("   - 使用 'kill -USR1 <pid>' 可以手动触发转储")
	fmt.Println("   - 程序异常退出时会自动转储")
}

// 演示错误处理和自动转储
func demonstrateCrashErrorHandling() {
	fmt.Println("\n=== 错误处理示例 ===")

	// 启用崩溃日志
	writers.EnableCrashLog()
	defer writers.DisableCrashLog()

	// 模拟业务函数
	if err := riskyBusinessFunction(); err != nil {
		log.Error("业务执行失败:", err)
		writers.DumpOnError(err) // 自动转储
	}

	// 演示panic处理
	defer writers.DumpOnPanic()

	// 模拟panic（注释掉避免真正panic）
	// panic("演示panic转储")
}

func riskyBusinessFunction() error {
	log.Info("执行业务逻辑")
	log.Debug("检查参数")
	log.Warning("发现潜在风险")

	// 模拟错误
	return fmt.Errorf("业务执行失败：数据验证错误")
}
