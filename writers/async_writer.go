package writers

import (
	"context"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

// AsyncWriter 异步批量写入器
type AsyncWriter struct {
	target               io.Writer
	buffer               chan []byte
	batchSize            int
	flushTime            time.Duration
	backpressureStrategy BackpressureStrategy
	maxBufferSize        int
	running              int64
	wg                   sync.WaitGroup
	ctx                  context.Context
	cancel               context.CancelFunc
	bytePool             sync.Pool

	mu                sync.RWMutex
	dynamicBuffer     [][]byte
	currentBufferSize int
}

// NewAsyncWriter 创建异步写入器（使用安全的默认配置）
func NewAsyncWriter(target io.Writer) *AsyncWriter {
	return NewAsyncWriterWithConfig(target, AsyncConfig{
		BufferSize:           50000,
		BatchSize:            1000,
		FlushTime:            time.Millisecond * 10,
		BackpressureStrategy: DefaultBlockWriteStrategy,
		MaxBufferSize:        200000,
	})
}

// BackpressureStrategy 背压策略接口
type BackpressureStrategy interface {
	Handle(w *AsyncWriter, buf []byte, dataLen int) (n int, err error)
	Name() string
	ProcessDynamicBuffer(w *AsyncWriter, batch *[][]byte)
	FlushAllDynamicBuffer(w *AsyncWriter, batch *[][]byte)
}

// BlockWriteStrategy 阻塞写入策略
type BlockWriteStrategy struct{}

func (s *BlockWriteStrategy) Name() string {
	return "block_write"
}

func (s *BlockWriteStrategy) ProcessDynamicBuffer(w *AsyncWriter, batch *[][]byte) {}

func (s *BlockWriteStrategy) FlushAllDynamicBuffer(w *AsyncWriter, batch *[][]byte) {}

func (s *BlockWriteStrategy) Handle(w *AsyncWriter, buf []byte, dataLen int) (n int, err error) {

	select {
	case w.buffer <- buf:
		return dataLen, nil
	case <-w.ctx.Done():
		w.bytePool.Put(buf) //nolint:SA6002 // 避免内存泄漏
		return 0, io.ErrClosedPipe
	}
}

// ExpandBufferStrategy 动态扩容策略
type ExpandBufferStrategy struct{}

func (s *ExpandBufferStrategy) Name() string {
	return "expand_buffer"
}

func (s *ExpandBufferStrategy) ProcessDynamicBuffer(w *AsyncWriter, batch *[][]byte) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if len(w.dynamicBuffer) > 0 {

		remaining := w.batchSize - len(*batch)
		if remaining > 0 {
			if remaining > len(w.dynamicBuffer) {
				remaining = len(w.dynamicBuffer)
			}

			*batch = append(*batch, w.dynamicBuffer[:remaining]...)

			if remaining == len(w.dynamicBuffer) {
				w.dynamicBuffer = w.dynamicBuffer[:0] // 保留底层数组，避免重新分配
			} else {
				copy(w.dynamicBuffer, w.dynamicBuffer[remaining:])
				w.dynamicBuffer = w.dynamicBuffer[:len(w.dynamicBuffer)-remaining]
			}
		}
	}
}

func (s *ExpandBufferStrategy) Handle(w *AsyncWriter, buf []byte, dataLen int) (n int, err error) {

	w.mu.Lock()

	if w.maxBufferSize > 0 && len(w.dynamicBuffer) >= w.maxBufferSize-w.currentBufferSize {

		w.mu.Unlock()
		select {
		case w.buffer <- buf:
			return dataLen, nil
		case <-w.ctx.Done():
			w.bytePool.Put(buf) //nolint:SA6002 // 避免内存泄漏
			return 0, io.ErrClosedPipe
		}
	}

	w.dynamicBuffer = append(w.dynamicBuffer, buf)
	w.mu.Unlock()
	return dataLen, nil
}

// ReturnErrorStrategy 返回错误策略
type ReturnErrorStrategy struct{}

func (s *ReturnErrorStrategy) Name() string {
	return "return_error"
}

func (s *ReturnErrorStrategy) ProcessDynamicBuffer(w *AsyncWriter, batch *[][]byte) {}

func (s *ReturnErrorStrategy) Handle(w *AsyncWriter, buf []byte, dataLen int) (n int, err error) {

	w.bytePool.Put(buf) //nolint:SA6002 // 释放未使用的内存
	return 0, fmt.Errorf("buffer full, cannot write %d bytes", dataLen)
}

// 预定义的策略实例
var (
	DefaultBlockWriteStrategy   = &BlockWriteStrategy{}
	DefaultExpandBufferStrategy = &ExpandBufferStrategy{}
	DefaultReturnErrorStrategy  = &ReturnErrorStrategy{}
)

// AsyncConfig 异步写入器配置
type AsyncConfig struct {
	BufferSize           int                  // 缓冲区大小
	BatchSize            int                  // 批量写入大小
	FlushTime            time.Duration        // 强制刷新时间
	BackpressureStrategy BackpressureStrategy // 背压策略（确保数据不丢失）
	MaxBufferSize        int                  // 动态扩容时的最大缓冲区大小，0表示无限制
}

// NewAsyncWriterWithConfig 创建带配置的异步写入器
func NewAsyncWriterWithConfig(target io.Writer, config AsyncConfig) *AsyncWriter {
	ctx, cancel := context.WithCancel(context.Background())

	strategy := config.BackpressureStrategy
	if strategy == nil {
		strategy = DefaultBlockWriteStrategy
	}

	w := &AsyncWriter{
		target:               target,
		buffer:               make(chan []byte, config.BufferSize),
		batchSize:            config.BatchSize,
		flushTime:            config.FlushTime,
		backpressureStrategy: strategy,
		maxBufferSize:        config.MaxBufferSize,
		currentBufferSize:    config.BufferSize,
		running:              1,
		ctx:                  ctx,
		cancel:               cancel,
		bytePool: sync.Pool{
			New: func() interface{} {
				return make([]byte, 0, 1024)
			},
		},
	}

	w.wg.Add(1)
	go w.backgroundWriter()

	return w
}

// Write 实现 io.Writer 接口
func (w *AsyncWriter) Write(p []byte) (n int, err error) {
	if atomic.LoadInt64(&w.running) == 0 {
		return 0, io.ErrClosedPipe
	}

	buf := w.bytePool.Get().([]byte)
	buf = buf[:0]
	buf = append(buf, p...)

	select {
	case w.buffer <- buf:
		return len(p), nil
	default:

		return w.handleBackpressure(buf, len(p))
	}
}

func (w *AsyncWriter) handleBackpressure(buf []byte, dataLen int) (n int, err error) {
	return w.backpressureStrategy.Handle(w, buf, dataLen)
}

// backgroundWriter 后台写入goroutine
func (w *AsyncWriter) backgroundWriter() {
	defer w.wg.Done()

	batch := make([][]byte, 0, w.batchSize)
	ticker := time.NewTicker(w.flushTime)
	defer ticker.Stop()

	for {
		select {
		case <-w.ctx.Done():

			w.flushRemaining(batch)
			return

		case data := <-w.buffer:
			batch = append(batch, data)

			w.backpressureStrategy.ProcessDynamicBuffer(w, &batch)

			if len(batch) >= w.batchSize {
				w.writeBatch(batch)
				batch = batch[:0] // 保留底层数组容量，避免重新分配内存
			}

		case <-ticker.C:

			w.backpressureStrategy.ProcessDynamicBuffer(w, &batch)

			if len(batch) > 0 {
				w.writeBatch(batch)
				batch = batch[:0] // 保留底层数组容量，避免重新分配内存
			}
		}
	}
}

// writeBatch 批量写入
func (w *AsyncWriter) writeBatch(batch [][]byte) {
	if len(batch) == 0 {
		return
	}

	totalSize := 0
	for _, data := range batch {
		totalSize += len(data)
	}

	bigBuf := make([]byte, 0, totalSize)
	for _, data := range batch {
		bigBuf = append(bigBuf, data...)
		w.bytePool.Put(data) //nolint:SA6002 // 重用内存，减少GC压力
	}

	w.target.Write(bigBuf)
}

// flushRemaining 处理剩余消息
func (w *AsyncWriter) flushRemaining(batch [][]byte) {

	for {
		select {
		case data := <-w.buffer:
			batch = append(batch, data)
		default:

			w.backpressureStrategy.ProcessDynamicBuffer(w, &batch)

			if len(batch) > 0 {
				w.writeBatch(batch)
			}
			return
		}
	}
}

// Close 关闭异步写入器
func (w *AsyncWriter) Close() error {
	if atomic.LoadInt64(&w.running) == 0 {
		return nil
	}

	atomic.StoreInt64(&w.running, 0)
	w.cancel()
	w.wg.Wait()

	select {
	case <-w.buffer:

	default:
		close(w.buffer)
	}

	return nil
}
