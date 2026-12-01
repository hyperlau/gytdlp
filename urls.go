package main

import (
	"fmt"
	"net/url"
	"strings"
)

// 每行一个 HTTP(S) 链接，跳过空行；行号保留原始输入位置，便于指出错误。
func parseDownloadURLs(text string) ([]string, int, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var urls []string
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parsed, err := url.Parse(line)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Hostname() == "" || strings.ContainsAny(line, " \t") {
			return nil, i + 1, fmt.Errorf("invalid HTTP(S) URL")
		}
		urls = append(urls, line)
	}
	return urls, 0, nil
}

func containsPlaylistURL(urls []string) bool {
	for _, url := range urls {
		// Spotify 列表始终展开歌曲；YouTube 的“单个/全部”弹窗不适用于它。
		if _, _, recognized, _ := spotifyLink(url); recognized {
			continue
		}
		if isPlaylistURL(url) {
			return true
		}
	}
	return false
}

// 使用参数列表传递链接，-- 明确结束选项；批量下载时单条失败仍继续后续链接。
func appendDownloadURLs(args, urls []string) []string {
	if len(urls) > 1 {
		args = append(args, "--no-abort-on-error")
	}
	args = append(args, "--")
	return append(args, urls...)
}
