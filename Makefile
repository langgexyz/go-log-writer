# Makefile for go-log-writer

.PHONY: help build test bench clean demo install examples

# 默认目标
help:
	@echo "go-log-writer - 高性能日志扩展库"
	@echo ""
	@echo "可用目标:"
	@echo "  build      - 构建项目"
	@echo "  test       - 运行测试"
	@echo "  bench      - 运行基准测试"
	@echo "  demo       - 运行演示程序"
	@echo "  examples   - 运行所有示例"
	@echo "  clean      - 清理生成的文件"
	@echo "  install    - 安装依赖"
	@echo "  fmt        - 格式化代码"
	@echo "  lint       - 代码检查"

# 构建项目
build:
	@echo "🔨 构建项目..."
	go build ./...
	go build -o bin/demo ./cmd/demo

# 运行测试
test:
	@echo "🧪 运行测试..."
	go test -v ./tests

# 运行基准测试
bench:
	@echo "🏁 运行基准测试..."
	go test -bench=. -benchmem ./tests

# 运行演示程序
demo: build
	@echo "🎬 运行演示程序..."
	./bin/demo -mode=crash -messages=100
	@echo ""
	./bin/demo -mode=async -messages=1000
	@echo ""
	./bin/demo -mode=combined -messages=500

# 运行所有示例
examples: build
	@echo "📚 运行示例程序..."
	@echo "=== CrashWriter 示例 ==="
	go run ./examples/crash_example.go
	@echo ""
	@echo "=== AsyncWriter 示例 ==="
	go run ./examples/async_example.go
	@echo ""
	@echo "=== 组合模式示例 ==="
	go run ./examples/combined_example.go

# 清理生成的文件
clean:
	@echo "🧹 清理生成的文件..."
	rm -rf bin/
	rm -f crash_*.log
	rm -f *.log

# 安装依赖
install:
	@echo "📦 安装依赖..."
	go mod download
	go mod tidy

# 格式化代码
fmt:
	@echo "✨ 格式化代码..."
	go fmt ./...

# 代码检查
lint:
	@echo "🔍 代码检查..."
	go vet ./...
	golint ./... || echo "golint not installed, skipping"

# 性能对比测试
perf-test: build
	@echo "⚡ 性能对比测试..."
	./bin/demo -mode=benchmark

# 快速测试（用于开发）
quick-test:
	@echo "⚡ 快速测试..."
	go test ./tests -run=TestCrashWriter_BasicWrite
	go test ./tests -run=TestAsyncWriter_BasicWrite

# 安装开发工具
dev-tools:
	@echo "🛠️  安装开发工具..."
	go install golang.org/x/lint/golint@latest
	go install golang.org/x/tools/cmd/goimports@latest

# 生成测试覆盖率报告
coverage:
	@echo "📊 生成测试覆盖率报告..."
	go test -coverprofile=coverage.out ./tests
	go tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# 压力测试
stress-test: build
	@echo "💪 压力测试..."
	./bin/demo -mode=async -messages=100000 -concurrent=10
	./bin/demo -mode=combined -duration=10s -concurrent=8

# 发布准备
release-check: clean install fmt lint test
	@echo "🚀 发布前检查..."
	@echo "✅ 所有检查通过，准备发布"

# 生成文档
docs:
	@echo "📖 生成文档..."
	go doc -all ./writers > API.md
	@echo "API文档已生成: API.md"

