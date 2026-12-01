package main

import (
	"fmt"
	"io"
	"sync"
	"time"
)

// 使用互斥锁协调下载协程写日志与 UI 切换控制台，避免关闭输出时仍在写入。
type consoleLogger struct {
	mu  sync.Mutex
	out io.WriteCloser
}

var debugLog consoleLogger

func (l *consoleLogger) enabled() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.out != nil
}

func (l *consoleLogger) setEnabled(enabled bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if enabled == (l.out != nil) {
		return nil
	}
	if enabled {
		out, err := openDebugConsole()
		if err != nil {
			return err
		}
		l.out = out
	} else {
		_ = l.out.Close()
		l.out = nil
		closeDebugConsole()
	}
	return nil
}

func (l *consoleLogger) printf(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.out != nil {
		fmt.Fprintf(l.out, "[%s] [DEBUG] %s\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, args...))
	}
}
