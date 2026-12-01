package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// ProgressTracker 增强的进度跟踪器
type ProgressTracker struct {
	total          int64
	downloaded     int64 // 使用原子操作访问
	startTime      time.Time
	lastUpdate     time.Time
	updateInterval time.Duration
	onProgress     func(downloaded, total int64, speed float64, percent float64)
	onStart        func(total int64)
	onComplete     func()
}

// NewProgressTracker 创建新的进度跟踪器
func NewProgressTracker(total int64, updateInterval time.Duration) *ProgressTracker {
	return &ProgressTracker{
		total:          total,
		downloaded:     0,
		startTime:      time.Now(),
		lastUpdate:     time.Now(),
		updateInterval: updateInterval,
	}
}

// SetCallbacks 设置回调函数
func (pt *ProgressTracker) SetCallbacks(
	onStart func(total int64),
	onProgress func(downloaded, total int64, speed float64, percent float64),
	onComplete func(),
) {
	pt.onStart = onStart
	pt.onProgress = onProgress
	pt.onComplete = onComplete
}

// Add 添加已下载的字节数
func (pt *ProgressTracker) Add(n int64) {
	downloaded := atomic.AddInt64(&pt.downloaded, n)

	// 检查是否需要更新进度
	now := time.Now()
	if now.Sub(pt.lastUpdate) >= pt.updateInterval || downloaded == pt.total {
		pt.lastUpdate = now

		if pt.onProgress != nil {
			elapsed := now.Sub(pt.startTime).Seconds()
			speed := 0.0
			if elapsed > 0 {
				speed = float64(downloaded) / elapsed / 1024 // KB/s
			}

			percent := 0.0
			if pt.total > 0 {
				percent = float64(downloaded) / float64(pt.total) * 100
			}

			pt.onProgress(downloaded, pt.total, speed, percent)
		}
	}

	// 如果是第一次调用，触发onStart
	if downloaded == n && pt.onStart != nil {
		pt.onStart(pt.total)
	}

	// 如果下载完成，触发onComplete
	if downloaded >= pt.total && pt.total > 0 && pt.onComplete != nil {
		pt.onComplete()
	}
}

// GetProgress 获取当前进度信息
func (pt *ProgressTracker) GetProgress() (downloaded, total int64, speed, percent float64) {
	downloaded = atomic.LoadInt64(&pt.downloaded)
	total = pt.total

	elapsed := time.Since(pt.startTime).Seconds()
	speed = 0.0
	if elapsed > 0 {
		speed = float64(downloaded) / elapsed / 1024 // KB/s
	}

	percent = 0.0
	if total > 0 {
		percent = float64(downloaded) / float64(total) * 100
	}

	return downloaded, total, speed, percent
}

// progressReader 包装读取器以跟踪进度
type progressReader struct {
	reader     io.Reader
	total      int64
	progress   func(downloaded, total int64)
	downloaded int64 // 使用原子操作访问
}

func (pr *progressReader) Read(p []byte) (int, error) {
	n, err := pr.reader.Read(p)
	if n > 0 {
		downloaded := atomic.AddInt64(&pr.downloaded, int64(n))
		if pr.progress != nil {
			pr.progress(downloaded, pr.total)
		}
	}
	return n, err
}

// enhancedProgressReader 使用 ProgressTracker 的增强版进度读取器
type enhancedProgressReader struct {
	reader  io.Reader
	tracker *ProgressTracker
}

func (epr *enhancedProgressReader) Read(p []byte) (int, error) {
	n, err := epr.reader.Read(p)
	if n > 0 {
		epr.tracker.Add(int64(n))
	}
	return n, err
}

// shouldRetry 判断错误是否应该重试
func shouldRetry(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()

	// 网络错误通常应该重试
	if strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "connection") ||
		strings.Contains(errStr, "network") ||
		strings.Contains(errStr, "reset") {
		return true
	}

	// 服务器错误（5xx）应该重试
	if strings.Contains(errStr, "50") || strings.Contains(errStr, "服务") {
		return true
	}

	// 其他错误（如404 Not Found）不应该重试
	return false
}

// downloadToWriterSingleAttempt 单次尝试的下载函数（不重试）
func downloadToWriterSingleAttempt(url string, writer io.Writer, progressFunc func(downloaded, total int64)) error {
	// 使用全局 HTTP 客户端
	// 发送 HTTP 请求
	resp, err := httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("下载失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载失败: %s", resp.Status)
	}

	// 获取文件总大小
	total := resp.ContentLength

	// 创建自定义读取器来跟踪进度
	reader := &progressReader{
		reader:     resp.Body,
		total:      total,
		progress:   progressFunc,
		downloaded: 0,
	}

	// 写入目标
	_, err = io.Copy(writer, reader)
	if err != nil {
		return fmt.Errorf("写入失败: %v", err)
	}

	return nil
}

// downloadToWriterWithRetry 带重试机制的通用下载函数
func downloadToWriterWithRetry(url string, writer io.Writer, progressFunc func(downloaded, total int64), maxRetries int) error {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		// 如果不是第一次尝试，等待一段时间（指数退避）
		if attempt > 0 {
			waitTime := time.Duration(attempt) * time.Second
			time.Sleep(waitTime)
		}

		// 尝试下载
		err := downloadToWriterSingleAttempt(url, writer, progressFunc)
		if err == nil {
			// 下载成功
			return nil
		}

		lastErr = err

		// 检查是否应该重试（网络错误或服务器错误）
		if shouldRetry(err) && attempt < maxRetries {
			continue
		}

		// 不应该重试或已达到最大重试次数
		break
	}

	if lastErr != nil {
		return fmt.Errorf("下载失败（重试 %d 次后）: %v", maxRetries, lastErr)
	}

	return lastErr
}

// downloadToWriter 通用下载函数，将内容下载到指定的 io.Writer，支持进度回调
func downloadToWriter(url string, writer io.Writer, progressFunc func(downloaded, total int64)) error {
	// 默认重试3次
	return downloadToWriterWithRetry(url, writer, progressFunc, 3)
}

// downloadToWriterWithEnhancedProgress 使用增强进度跟踪的下载函数
func downloadToWriterWithEnhancedProgress(url string, writer io.Writer, tracker *ProgressTracker) error {
	// 使用全局 HTTP 客户端
	// 发送 HTTP 请求
	resp, err := httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("下载失败: %v", err)
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("下载失败: %s", resp.Status)
	}

	// 获取文件总大小
	total := resp.ContentLength

	// 更新跟踪器的总大小（如果之前未知）
	if tracker.total == 0 && total > 0 {
		tracker.total = total
	}

	// 创建增强进度读取器
	reader := &enhancedProgressReader{
		reader:  resp.Body,
		tracker: tracker,
	}

	// 写入目标
	_, err = io.Copy(writer, reader)
	if err != nil {
		return fmt.Errorf("写入失败: %v", err)
	}

	return nil
}

// downloadFileWithProgress 下载文件到指定路径，支持进度回调
func downloadFileWithProgress(url, filepath string, progressFunc func(downloaded, total int64)) error {
	// 创建文件
	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	// 使用公共下载函数
	return downloadToWriter(url, out, progressFunc)
}
