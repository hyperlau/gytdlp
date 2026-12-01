package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	fynetest "fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestDownloadProgress(t *testing.T) {
	m := &downloadMonitor{}
	m.begin("https://example.org/playlist", 1, 3)
	m.consume("GYTDLP_ITEM:2:4:https://example.org/song")
	m.consume(`GYTDLP_PROGRESS:{"downloaded_bytes":50,"total_bytes":100}`)
	if m.url != "https://example.org/song" || m.current != .375 || math.Abs(m.overall-1.375/3) > 1e-9 {
		t.Fatalf("incorrect playlist progress: %+v", m)
	}
	m.consume("GYTDLP_PROGRESS:invalid")
	m.consume(`GYTDLP_PROGRESS:{"downloaded_bytes":100,"total_bytes":0}`)
	if m.current != .375 {
		t.Fatal("invalid output changed progress")
	}
	m.begin("https://example.org/next", 2, 3)
	m.consume(`GYTDLP_PROGRESS:{"downloaded_bytes":50,"total_bytes_estimate":100}`)
	if m.current != .5 || m.overall != 2.5/3 {
		t.Fatal("next URL did not reset progress")
	}
	m.consume(`GYTDLP_PROGRESS:{"downloaded_bytes":100,"total_bytes":100}`)
	if m.current >= 1 {
		t.Fatal("conversion must finish before 100%")
	}
	m.finishURL()
	if m.current != 1 || m.overall != 1 {
		t.Fatal("completion did not reach 100%")
	}
}

func TestConcurrentBoundedDownloadLogs(t *testing.T) {
	m := &downloadMonitor{}
	var workers sync.WaitGroup
	for i := 0; i < 4; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for n := 0; n < 1000; n++ {
				m.log("line")
			}
		}()
	}
	workers.Wait()
	if len(m.lines) != 1000 || !m.dirty {
		t.Fatal("log buffer is not bounded")
	}
}

// 通过测试程序自身模拟子进程，验证两路输出读取和失败后继续下一 URL。
func TestDownloadProcess(t *testing.T) {
	if os.Getenv("GYTDLP_TEST_PROCESS") != "1" {
		return
	}
	url := os.Args[len(os.Args)-1]
	fmt.Println(`GYTDLP_PROGRESS:{"downloaded_bytes":50,"total_bytes":100}`)
	fmt.Fprintln(os.Stderr, "stderr: "+url)
	if strings.Contains(url, "fail") {
		os.Exit(1)
	}
	fmt.Println("done: " + url)
	os.Exit(0)
}

func TestDownloadQueueContinuesAfterFailure(t *testing.T) {
	t.Setenv("GYTDLP_TEST_PROCESS", "1")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	m := &downloadMonitor{}
	failures := runDownloadQueue(executable, []string{"-test.run=^TestDownloadProcess$", "--"}, []string{"https://example.org/first", "https://example.org/fail", "https://example.org/last"}, m)
	if failures != 1 || m.overall != 1 {
		t.Fatalf("failures=%d, overall=%f", failures, m.overall)
	}
	logs := strings.Join(m.lines, "\n")
	if !strings.Contains(logs, "done: https://example.org/last") || !strings.Contains(logs, "stderr: https://example.org/first") {
		t.Fatalf("missing output: %s", logs)
	}
	if !strings.HasSuffix(m.lines[len(m.lines)-1], "\nhttps://example.org/fail") {
		t.Fatal("failed URL summary must be the last log entry")
	}
}

func TestFailedURLSummaryDeduplicatesAndKeepsAllLinks(t *testing.T) {
	m := &downloadMonitor{}
	missing := filepath.Join(t.TempDir(), "missing-downloader.exe")
	urls := []string{"https://example.org/first", "https://example.org/first", "https://example.org/last"}
	if failures := runDownloadQueue(missing, nil, urls, m); failures != 3 {
		t.Fatalf("failures=%d", failures)
	}
	summary := m.lines[len(m.lines)-1]
	if !strings.HasSuffix(summary, "\nhttps://example.org/first\nhttps://example.org/last") || strings.Count(summary, "https://example.org/first") != 1 {
		t.Fatalf("incorrect summary: %s", summary)
	}
}

func TestSuccessfulQueueHasNoFailedURLSummary(t *testing.T) {
	t.Setenv("GYTDLP_TEST_PROCESS", "1")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	m := &downloadMonitor{}
	if failures := runDownloadQueue(executable, []string{"-test.run=^TestDownloadProcess$", "--"}, []string{"https://example.org/success"}, m); failures != 0 {
		t.Fatal("successful URL failed")
	}
	for _, line := range m.lines {
		if strings.HasPrefix(line, "\n") {
			t.Fatal("unexpected failure summary")
		}
	}
}

func TestDownloadDetailsToggle(t *testing.T) {
	app := fynetest.NewApp()
	defer app.Quit()
	if err := InitI18n(Config{Language: "zh-CN"}); err != nil {
		t.Fatal(err)
	}
	m := newDownloadMonitor(app, []string{"https://example.org/video"})
	defer func() { m.finish("done"); m.window.Close() }()
	content := m.window.Content().(*fyne.Container)
	var details *fyne.Container
	var header *fyne.Container
	for _, object := range content.Objects {
		c, ok := object.(*fyne.Container)
		if !ok {
			continue
		}
		if len(c.Objects) == 8 {
			header = c
		} else {
			details = c
		}
	}
	if details == nil || header == nil || details.Visible() {
		t.Fatal("details should start collapsed")
	}
	toggle := header.Objects[len(header.Objects)-1].(*widget.Button)
	fynetest.Tap(toggle)
	if !details.Visible() {
		t.Fatal("details did not expand")
	}
	fynetest.Tap(toggle)
	if details.Visible() {
		t.Fatal("details did not collapse")
	}
}
