package main

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// 用本地 HTTP 服务模拟首次启动只有主程序的情况，验证两个工具的下载和进度回调。
func TestPrepareMissingTools(t *testing.T) {
	original := platformConfig
	t.Cleanup(func() { platformConfig = original })
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	entry, err := zw.Create("bun-windows-x64/bun.exe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("bun fixture")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bun" {
			_, _ = w.Write(archive.Bytes())
		} else {
			_, _ = w.Write([]byte("yt-dlp fixture"))
		}
	}))
	defer server.Close()
	platformConfig = PlatformConfig{OS: "windows", ToolsDir: t.TempDir(), YtDlpFilename: "yt-dlp.exe", BunFilename: "bun.exe", YtDlpDownloadURL: server.URL + "/ytdlp", BunDownloadURL: server.URL + "/bun"}
	seen := map[string]bool{}
	progress := func(tool string, downloaded, total int64) { requests++; seen[tool] = true }
	if !checkAndDownloadTools(func(string) {}, progress) {
		t.Fatal("tool preparation failed")
	}
	for filename, want := range map[string]string{"yt-dlp.exe": "yt-dlp fixture", "bun.exe": "bun fixture"} {
		got, err := os.ReadFile(filepath.Join(platformConfig.ToolsDir, filename))
		if err != nil || string(got) != want {
			t.Fatalf("%s: %q, %v", filename, got, err)
		}
	}
	if !seen["yt-dlp"] || !seen["Bun"] {
		t.Fatalf("missing tool progress: %v", seen)
	}
	before := requests
	if !checkAndDownloadTools(func(string) {}, progress) {
		t.Fatal("existing tools check failed")
	}
	if requests != before {
		t.Fatal("existing tools were downloaded again")
	}
}
