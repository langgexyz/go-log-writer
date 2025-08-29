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

	crashWriter := writers.NewCrashWriter(2000)
	log.SetWriter(crashWriter)

	fmt.Println("✅ 崩溃日志已启用，开始记录...")

	log.Info("应用启动成功")
	log.Debug("加载配置文件")
	log.Info("连接数据库")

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

	logger := log.NewLogger()
	logger.PushPrefix("订单服务")
	logger.Info("开始处理订单")
	logger.PushPrefix("支付模块")
	logger.Warning("支付接口响应慢")
	logger.Error("支付失败，需要重试")
	logger.PopPrefix()
	logger.Info("订单处理完成")

	log.Error("数据库连接中断")
	log.Error("重试3次仍然失败")
	log.Fatal("系统无法继续运行")

	fmt.Println("\n💥 模拟系统崩溃，触发日志转储...")

	if err := crashWriter.Dump("示例：模拟系统崩溃"); err != nil {
		fmt.Printf("转储失败: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n示例完成")
}
