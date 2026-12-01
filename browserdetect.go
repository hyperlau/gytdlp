package main

import (
	"os"
	"os/exec"
	"runtime"
)

// BrowserInfo 存储浏览器信息
type BrowserInfo struct {
	Name        string // yt-dlp 参数名，如 "chrome"
	Path        string // 浏览器可执行文件路径
	DisplayName string // 显示名称，如 "Google Chrome"
}

// DetectInstalledBrowsers 返回系统中已安装的浏览器列表
func DetectInstalledBrowsers() []BrowserInfo {
	var browsers []BrowserInfo

	// Windows
	if runtime.GOOS == "windows" {
		check := map[string]struct {
			path        string
			displayName string
		}{
			"chrome":   {`C:\Program Files\Google\Chrome\Application\chrome.exe`, "Google Chrome"},
			"chrome2":  {`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`, "Google Chrome (x86)"},
			"edge":     {`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`, "Microsoft Edge"},
			"edge2":    {`C:\Program Files\Microsoft\Edge\Application\msedge.exe`, "Microsoft Edge (x64)"},
			"firefox":  {`C:\Program Files\Mozilla Firefox\firefox.exe`, "Mozilla Firefox"},
			"firefox2": {`C:\Program Files (x86)\Mozilla Firefox\firefox.exe`, "Mozilla Firefox (x86)"},
			"brave":    {`C:\Program Files\BraveSoftware\Brave-Browser\Application\brave.exe`, "Brave Browser"},
			"brave2":   {`C:\Program Files (x86)\BraveSoftware\Brave-Browser\Application\brave.exe`, "Brave Browser (x86)"},
		}

		for name, info := range check {
			if _, err := os.Stat(info.path); err == nil {
				browsers = append(browsers, BrowserInfo{
					Name:        normalizeName(name),
					Path:        info.path,
					DisplayName: info.displayName,
				})
			}
		}
	}

	// macOS
	if runtime.GOOS == "darwin" {
		check := map[string]struct {
			path        string
			displayName string
		}{
			"chrome":  {"/Applications/Google Chrome.app", "Google Chrome"},
			"edge":    {"/Applications/Microsoft Edge.app", "Microsoft Edge"},
			"firefox": {"/Applications/Firefox.app", "Mozilla Firefox"},
			"brave":   {"/Applications/Brave Browser.app", "Brave Browser"},
		}

		for name, info := range check {
			if _, err := os.Stat(info.path); err == nil {
				browsers = append(browsers, BrowserInfo{
					Name:        name,
					Path:        info.path,
					DisplayName: info.displayName,
				})
			}
		}
	}

	// Linux
	if runtime.GOOS == "linux" {
		check := map[string]string{
			"google-chrome":  "Google Chrome",
			"chromium":       "Chromium",
			"brave-browser":  "Brave Browser",
			"firefox":        "Mozilla Firefox",
			"microsoft-edge": "Microsoft Edge",
		}

		for bin, displayName := range check {
			if path, err := exec.LookPath(bin); err == nil {
				browsers = append(browsers, BrowserInfo{
					Name:        normalizeName(bin),
					Path:        path,
					DisplayName: displayName,
				})
			}
		}
	}

	// 添加 "不使用 Cookie" 选项
	browsers = append([]BrowserInfo{
		{
			Name:        "none",
			Path:        "",
			DisplayName: "不使用 Cookie",
		},
	}, browsers...)

	return uniqueBrowsers(browsers)
}

// normalizeName 将浏览器名称标准化为 yt-dlp 接受的参数名
func normalizeName(name string) string {
	switch {
	case name == "chrome" || name == "chrome2" || name == "google-chrome":
		return "chrome"
	case name == "edge" || name == "edge2" || name == "microsoft-edge":
		return "edge"
	case name == "firefox" || name == "firefox2":
		return "firefox"
	case name == "brave" || name == "brave2" || name == "brave-browser":
		return "brave"
	case name == "chromium":
		return "chromium"
	}
	return name
}

// uniqueBrowsers 去重浏览器列表
func uniqueBrowsers(list []BrowserInfo) []BrowserInfo {
	seen := map[string]bool{}
	var result []BrowserInfo

	for _, b := range list {
		if !seen[b.Name] {
			seen[b.Name] = true
			result = append(result, b)
		}
	}
	return result
}

// IsBrowserCookieSupported 检查浏览器是否支持 cookie 导入
func IsBrowserCookieSupported(browserName string) bool {
	supportedBrowsers := map[string]bool{
		"chrome":   true,
		"edge":     true,
		"firefox":  true,
		"brave":    true,
		"chromium": true,
		"opera":    true,
		"vivaldi":  true,
	}
	return supportedBrowsers[browserName]
}
