package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// PlatformConfig 存储所有跨平台相关的配置
type PlatformConfig struct {
	// 平台标识
	OS string

	// 工具文件名
	YtDlpFilename string
	BunFilename   string

	// 下载 URL
	YtDlpDownloadURL string
	BunDownloadURL   string

	// 系统命令
	FileManagerCmd  string
	FileManagerArgs []string

	// 默认路径
	DefaultDownloadPath string

	// 工具目录
	ToolsDir string
}

// 全局平台配置
var platformConfig PlatformConfig

// 工具下载互斥锁，保护 checkAndDownloadTools 函数的并发访问
var toolsCheckMutex sync.Mutex

// 全局HTTP客户端，重用以减少资源消耗
var httpClient = &http.Client{
	Timeout: 5 * time.Minute, // 5分钟超时，适合大文件下载
	Transport: &http.Transport{
		MaxIdleConns:        10,
		IdleConnTimeout:     30 * time.Second,
		DisableCompression:  false,
		DisableKeepAlives:   false,
		MaxIdleConnsPerHost: 5,
	},
}

// initPlatformConfig 初始化平台配置
func initPlatformConfig() {
	platformConfig.OS = runtime.GOOS

	// 根据平台设置配置
	switch runtime.GOOS {
	case "windows":
		platformConfig.YtDlpFilename = "yt-dlp.exe"
		platformConfig.BunFilename = "bun.exe"
		platformConfig.YtDlpDownloadURL = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe"
		platformConfig.BunDownloadURL = "https://github.com/oven-sh/bun/releases/latest/download/bun-windows-x64.zip"
		platformConfig.FileManagerCmd = "explorer"
		platformConfig.FileManagerArgs = []string{}
		// Windows: 工具下载到程序所在目录
		platformConfig.ToolsDir = "."
		if exePath, err := os.Executable(); err == nil {
			platformConfig.ToolsDir = filepath.Dir(exePath)
		}

	case "darwin": // macOS
		platformConfig.YtDlpFilename = "yt-dlp_macos"
		platformConfig.BunFilename = "bun"
		platformConfig.YtDlpDownloadURL = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp_macos"
		platformConfig.BunDownloadURL = "https://github.com/oven-sh/bun/releases/latest/download/bun-darwin-x64.zip"
		// 通用 macOS 程序按实际运行架构下载 Bun，Apple Silicon 不依赖 Rosetta。
		if runtime.GOARCH == "arm64" {
			platformConfig.BunDownloadURL = "https://github.com/oven-sh/bun/releases/latest/download/bun-darwin-aarch64.zip"
		}
		platformConfig.FileManagerCmd = "open"
		platformConfig.FileManagerArgs = []string{}
		// macOS: 工具下载到 ~/Library/Application Support/gytdlp/
		home, _ := os.UserHomeDir()
		platformConfig.ToolsDir = filepath.Join(home, "Library", "Application Support", "gytdlp")

	default: // Linux and others
		platformConfig.YtDlpFilename = "yt-dlp_linux"
		platformConfig.BunFilename = "bun"
		platformConfig.YtDlpDownloadURL = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp_linux"
		platformConfig.BunDownloadURL = "https://github.com/oven-sh/bun/releases/latest/download/bun-linux-x64.zip"
		platformConfig.FileManagerCmd = "xdg-open"
		platformConfig.FileManagerArgs = []string{}
		// Linux: 工具下载到程序所在目录
		platformConfig.ToolsDir = "."
	}

	// 创建工具目录（如果不存在）
	if platformConfig.ToolsDir != "." {
		if _, err := os.Stat(platformConfig.ToolsDir); os.IsNotExist(err) {
			os.MkdirAll(platformConfig.ToolsDir, 0755)
		}
	}

	// 设置默认下载路径
	home, err := os.UserHomeDir()
	if err != nil {
		platformConfig.DefaultDownloadPath = "."
		return
	}

	downloads := filepath.Join(home, "Downloads")
	if platformConfig.OS != "windows" && platformConfig.OS != "darwin" {
		// Linux 和其他系统：检查目录是否存在，不存在则创建
		if _, err := os.Stat(downloads); os.IsNotExist(err) {
			os.MkdirAll(downloads, 0755)
		}
	}
	platformConfig.DefaultDownloadPath = downloads
}

// openFolder 打开文件夹
func openFolder(path string) error {
	args := append(platformConfig.FileManagerArgs, path)
	cmd := exec.Command(platformConfig.FileManagerCmd, args...)
	return cmd.Start()
}

// isPlaylistURL 检查 URL 是否包含播放列表
func isPlaylistURL(url string) bool {
	return strings.Contains(url, "list=") || strings.Contains(url, "playlist")
}

func main() {
	// 初始化平台配置
	initPlatformConfig()

	// 获取默认下载路径
	defaultPath := platformConfig.DefaultDownloadPath

	// 加载配置文件 - 在创建任何控件之前加载
	var config Config
	var err error
	config, err = LoadConfig()
	if err != nil {
		config = DefaultConfig()
		config.DownloadPath = defaultPath
	}

	// 如果配置中的下载路径为空，使用默认路径
	if config.DownloadPath == "" {
		config.DownloadPath = defaultPath
	}

	// 初始化多语言系统 - 在创建任何控件之前初始化
	if err := InitI18n(config); err != nil {
		// 如果初始化失败，继续使用默认语言
		_ = err // 明确忽略错误以避免空分支警告
	}

	// 创建应用程序
	myApp := app.New()
	myApp.SetIcon(appIcon)
	window := myApp.NewWindow(T("app.title"))
	window.SetIcon(appIcon)
	if err := debugLog.setEnabled(config.DebugConsole); err != nil {
		config.DebugConsole = false
	}
	debugConsoleCheck := widget.NewCheck(T("ui.debug_console"), nil)
	debugConsoleCheck.SetChecked(config.DebugConsole)
	// 创建界面组件 - 使用翻译函数
	urlEntry := widget.NewMultiLineEntry()
	urlEntry.SetMinRowsVisible(3)
	urlEntry.Wrapping = fyne.TextWrapWord
	urlEntry.SetPlaceHolder(T("ui.url_placeholder"))

	// 下载路径输入框
	pathEntry := widget.NewEntry()
	pathEntry.SetText(config.DownloadPath)
	pathEntry.SetPlaceHolder(T("ui.path_placeholder"))

	// 浏览文件夹按钮
	browseBtn := widget.NewButton(T("ui.browse"), nil)

	var activeMonitor atomic.Pointer[downloadMonitor]

	// 帮助信息文本框
	helpText := widget.NewMultiLineEntry()
	// 设置初始帮助文本 - 使用翻译
	helpText.SetText(T("help.title") + "\n\n" + T("help.content"))
	helpText.Disable()
	helpText.Wrapping = fyne.TextWrapWord
	// 设置文本框为10行高度
	helpText.SetMinRowsVisible(10)

	downloadBtn := widget.NewButton(T("ui.download"), nil)
	downloadBtn.Importance = widget.HighImportance

	// 下载工具按钮
	downloadToolsBtn := widget.NewButton(T("ui.download_tools"), nil)

	spotifyOptions := spotifyCredentials{
		AccessToken: strings.TrimSpace(os.Getenv("SPOTIFY_ACCESS_TOKEN")),
	}
	spotifySettingsBtn := widget.NewButton(T("spotify.settings"), func() {
		token := widget.NewPasswordEntry()
		token.SetText(spotifyOptions.AccessToken)
		note := widget.NewLabel(T("spotify.settings_note"))
		note.Wrapping = fyne.TextWrapWord
		form := dialog.NewForm(T("spotify.settings"), T("spotify.apply"), T("messages.cancel"), []*widget.FormItem{
			widget.NewFormItem("", note), widget.NewFormItem(T("spotify.access_token"), token),
		}, func(apply bool) {
			if !apply {
				return
			}
			spotifyOptions = spotifyCredentials{AccessToken: strings.TrimSpace(token.Text)}
		}, window)
		form.Resize(fyne.NewSize(600, 350))
		form.Show()
	})

	// 下载选项 - 使用翻译
	formatOptions := []string{
		T("ui.format_options.auto"),
		T("ui.format_options.mp4"),
		T("ui.format_options.mkv"),
		T("ui.format_options.audio"),
	}
	formatSelect := widget.NewSelect(formatOptions, nil)
	// 设置默认选项
	formatSelect.SetSelected(T("ui.format_options.auto"))

	// Cookie 导入选项 - 使用翻译
	cookieOptions := []string{
		T("ui.cookie_options.none"),
		T("ui.cookie_options.auto"),
		T("ui.cookie_options.manual"),
	}
	cookieSelect := widget.NewSelect(cookieOptions, nil)
	cookieSelect.SetSelected(T("ui.cookie_options.auto"))

	// Cookie 文件路径输入框（手动导入时显示）
	cookieFileEntry := widget.NewEntry()
	cookieFileEntry.SetPlaceHolder(T("ui.cookie_file_placeholder"))
	cookieFileEntry.Disable() // 默认禁用，只有选择手动导入时才启用

	// 浏览 Cookie 文件按钮
	browseCookieBtn := widget.NewButton(T("ui.browse"), nil)
	browseCookieBtn.Disable() // 默认禁用

	// 语言选择器 - 使用翻译
	languageOptions := []string{
		T("ui.language_options.zh-CN"),
		T("ui.language_options.en"),
	}
	languageSelect := widget.NewSelect(languageOptions, nil)
	// 根据当前语言设置默认选项
	currentLang := GetCurrentLang()
	switch currentLang {
	case "zh-CN":
		languageSelect.SetSelected(T("ui.language_options.zh-CN"))
	case "en":
		languageSelect.SetSelected(T("ui.language_options.en"))
	default:
		languageSelect.SetSelected(T("ui.language_options.zh-CN"))
	}

	// UI 更新互斥锁，防止并发 UI 更新导致竞态条件
	var uiMutex sync.Mutex

	// 下载状态管理，防止并发下载冲突
	var (
		isDownloading       = false
		isDownloadingTools  = false
		globalDownloadMutex sync.Mutex // 全局下载互斥锁，协调工具下载和视频下载
	)

	// 检查是否可以开始下载（视频或工具）
	canStartDownload := func(downloadType string) bool {
		globalDownloadMutex.Lock()
		defer globalDownloadMutex.Unlock()

		// 检查是否有任何下载在进行中
		if isDownloading || isDownloadingTools {
			return false
		}

		// 根据下载类型设置相应的状态
		switch downloadType {
		case "video":
			isDownloading = true
		case "tools":
			isDownloadingTools = true
		}
		return true
	}

	// 结束下载，重置状态
	endDownload := func(downloadType string) {
		globalDownloadMutex.Lock()
		defer globalDownloadMutex.Unlock()

		switch downloadType {
		case "video":
			isDownloading = false
		case "tools":
			isDownloadingTools = false
		}
	}

	appendLog := func(msg string) {
		debugLog.printf("%s", msg)
		if monitor := activeMonitor.Load(); monitor != nil {
			monitor.log(msg)
		}
	}

	// 创建底部提示（小字体，不占用太多空间）- 使用翻译函数
	bottomHint := widget.NewLabel(T("hints.default"))
	bottomHint.TextStyle = fyne.TextStyle{Italic: true}
	// 中英文提示长度不同，允许换行，避免英文文本撑大窗口的最小宽度。
	bottomHint.Wrapping = fyne.TextWrapWord

	// 更新底部提示的函数
	updateBottomHint := func(msg string) {
		fyne.Do(func() {
			uiMutex.Lock()
			defer uiMutex.Unlock()
			bottomHint.SetText(msg)
			bottomHint.Refresh()
		})
	}

	// 加载配置文件 - 使用翻译
	appendLog(T("messages.loading_config"))
	// 注意：配置已经在函数开头加载，这里只需要记录日志
	appendLog(T("messages.config_load_success"))

	// 设置下载选项 - 使用翻译后的选项
	if config.DownloadOption != "" {
		// 检查下载选项是否有效
		validFormat := false
		for _, option := range formatOptions {
			if option == config.DownloadOption {
				validFormat = true
				break
			}
		}
		if validFormat {
			formatSelect.SetSelected(config.DownloadOption)
			appendLog(fmt.Sprintf(T("messages.format_option_set"), config.DownloadOption))
		} else {
			appendLog(fmt.Sprintf("配置中的下载选项无效: %s，使用默认选项", config.DownloadOption))
			config.DownloadOption = T("ui.format_options.auto")
			formatSelect.SetSelected(config.DownloadOption)
		}
	}

	// 设置 Cookie 导入选项 - 使用翻译后的选项
	if config.CookieOption != "" {
		// 检查 Cookie 选项是否有效
		validCookieOption := false
		for _, option := range cookieOptions {
			if option == config.CookieOption {
				validCookieOption = true
				break
			}
		}
		if validCookieOption {
			cookieSelect.SetSelected(config.CookieOption)
			appendLog(fmt.Sprintf(T("messages.cookie_option_set"), config.CookieOption))
			// 触发选项变化处理，以更新 Cookie 文件输入框状态
			// 只有在 OnChanged 已经被设置时才调用
			if cookieSelect.OnChanged != nil {
				cookieSelect.OnChanged(config.CookieOption)
			} else {
				// 手动设置 Cookie 文件输入框状态
				switch config.CookieOption {
				case T("ui.cookie_options.none"):
					cookieFileEntry.Disable()
					browseCookieBtn.Disable()
				case T("ui.cookie_options.auto"):
					cookieFileEntry.Disable()
					browseCookieBtn.Disable()
				case T("ui.cookie_options.manual"):
					cookieFileEntry.Enable()
					browseCookieBtn.Enable()
				}
			}
		} else {
			appendLog(fmt.Sprintf("配置中的 Cookie 选项无效: %s，使用默认选项", config.CookieOption))
			config.CookieOption = T("ui.cookie_options.auto")
			cookieSelect.SetSelected(config.CookieOption)
			// 只有在 OnChanged 已经被设置时才调用
			if cookieSelect.OnChanged != nil {
				cookieSelect.OnChanged(config.CookieOption)
			} else {
				// 手动设置 Cookie 文件输入框状态
				cookieFileEntry.Disable()
				browseCookieBtn.Disable()
			}
		}
	}

	// 设置 Cookie 文件路径
	if config.CookieFilePath != "" {
		cookieFileEntry.SetText(config.CookieFilePath)
		appendLog(fmt.Sprintf("已设置 Cookie 文件路径: %s", config.CookieFilePath))
	}

	// 设置语言 - 已经在开头设置过了，这里只需要记录日志
	appendLog(fmt.Sprintf(T("messages.language_set"), GetCurrentLang()))

	// 创建标签变量，以便可以更新 - 使用翻译函数
	titleLabel := widget.NewLabelWithStyle(T("app.title"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	urlLabel := widget.NewLabel(T("ui.url_label"))
	pathLabel := widget.NewLabel(T("ui.path_label"))
	formatLabel := widget.NewLabel(T("ui.format_label"))
	cookieLabel := widget.NewLabel(T("ui.cookie_label"))
	languageLabel := widget.NewLabel(T("ui.language_label"))
	helpTitleLabel := widget.NewLabelWithStyle(T("help.title"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	// 实际的UI更新逻辑
	updateUITextsLogic := func() {
		uiMutex.Lock()
		defer uiMutex.Unlock()

		// 更新窗口标题
		window.SetTitle(T("app.title"))
		debugConsoleCheck.SetText(T("ui.debug_console"))

		// 更新按钮文本
		downloadBtn.SetText(T("ui.download"))
		downloadToolsBtn.SetText(T("ui.download_tools"))
		spotifySettingsBtn.SetText(T("spotify.settings"))
		browseBtn.SetText(T("ui.browse"))
		browseCookieBtn.SetText(T("ui.browse"))

		// 更新占位符文本
		urlEntry.SetPlaceHolder(T("ui.url_placeholder"))
		pathEntry.SetPlaceHolder(T("ui.path_placeholder"))
		cookieFileEntry.SetPlaceHolder(T("ui.cookie_file_placeholder"))

		// 更新标签文本
		titleLabel.SetText(T("app.title"))
		titleLabel.Alignment = fyne.TextAlignCenter
		titleLabel.TextStyle = fyne.TextStyle{Bold: true}

		urlLabel.SetText(T("ui.url_label"))
		pathLabel.SetText(T("ui.path_label"))
		formatLabel.SetText(T("ui.format_label"))
		cookieLabel.SetText(T("ui.cookie_label"))
		languageLabel.SetText(T("ui.language_label"))
		helpTitleLabel.SetText(T("help.title"))
		helpTitleLabel.Alignment = fyne.TextAlignCenter
		helpTitleLabel.TextStyle = fyne.TextStyle{Bold: true}

		// 更新下拉菜单选项
		// 保存当前选中项的索引
		formatIndex := formatSelect.SelectedIndex()
		cookieIndex := cookieSelect.SelectedIndex()
		languageIndex := languageSelect.SelectedIndex()

		// 更新下载格式选项
		formatOptions := []string{
			T("ui.format_options.auto"),
			T("ui.format_options.mp4"),
			T("ui.format_options.mkv"),
			T("ui.format_options.audio"),
		}
		formatSelect.Options = formatOptions

		// 恢复格式选择器的选中项索引
		if formatIndex >= 0 && formatIndex < len(formatSelect.Options) {
			formatSelect.SetSelectedIndex(formatIndex)
		} else if len(formatSelect.Options) > 0 {
			formatSelect.SetSelectedIndex(0) // 默认选择第一个
		}

		// 更新Cookie导入选项
		cookieOptions := []string{
			T("ui.cookie_options.none"),
			T("ui.cookie_options.auto"),
			T("ui.cookie_options.manual"),
		}
		cookieSelect.Options = cookieOptions

		// 恢复Cookie选择器的选中项索引
		if cookieIndex >= 0 && cookieIndex < len(cookieSelect.Options) {
			cookieSelect.SetSelectedIndex(cookieIndex)
		} else if len(cookieSelect.Options) > 0 {
			cookieSelect.SetSelectedIndex(0) // 默认选择第一个
		}

		// 更新语言选项
		languageOptions := []string{
			T("ui.language_options.zh-CN"),
			T("ui.language_options.en"),
		}
		languageSelect.Options = languageOptions

		// 恢复语言选择器的选中项索引
		// 临时保存并清空OnChanged回调，防止循环触发
		originalLanguageCallback := languageSelect.OnChanged
		languageSelect.OnChanged = nil

		if languageIndex >= 0 && languageIndex < len(languageSelect.Options) {
			languageSelect.SetSelectedIndex(languageIndex)
		} else if len(languageSelect.Options) > 0 {
			// 根据当前语言设置
			currentLang := GetCurrentLang()
			switch currentLang {
			case "zh-CN":
				languageSelect.SetSelected(T("ui.language_options.zh-CN"))
			case "en":
				languageSelect.SetSelected(T("ui.language_options.en"))
			}
		}

		// 恢复OnChanged回调
		languageSelect.OnChanged = originalLanguageCallback

		// 更新底部提示
		bottomHint.SetText(T("hints.default"))
		bottomHint.Refresh()

		// 更新帮助文本
		helpText.SetText(T("help.title") + "\n\n" + T("help.content"))

		// 刷新UI - 只有在窗口内容已设置时才刷新
		if window.Content() != nil {
			window.Content().Refresh()
			appendLog(T("messages.ui_updated"))
		} else {
			appendLog("警告: 窗口内容为空，无法刷新UI")
		}
	}

	// 更新UI文本的函数（包装器，确保在UI线程中执行）
	updateUITexts := func() {
		fyne.Do(updateUITextsLogic)
	}
	// 保存配置的函数
	saveConfig := func() {
		// 更新配置对象
		config.DownloadPath = strings.TrimSpace(pathEntry.Text)
		config.DownloadOption = formatSelect.Selected
		config.CookieOption = cookieSelect.Selected
		config.CookieFilePath = strings.TrimSpace(cookieFileEntry.Text)
		config.Language = GetCurrentLang()
		config.DebugConsole = debugConsoleCheck.Checked

		// 保存到文件
		if err := SaveConfigWithDefaults(config); err != nil {
			appendLog(fmt.Sprintf("保存配置文件失败: %v", err))
		} else {
			appendLog(T("messages.config_saved"))
		}
	}

	// 延迟保存配置的函数（防抖）
	var saveConfigTimer *time.Timer
	delayedSaveConfig := func() {
		if saveConfigTimer != nil {
			saveConfigTimer.Stop()
		}
		saveConfigTimer = time.AfterFunc(1*time.Second, func() {
			fyne.Do(func() {
				saveConfig()
			})
		})
	}

	debugConsoleCheck.OnChanged = func(enabled bool) {
		if err := debugLog.setEnabled(enabled); err != nil {
			debugConsoleCheck.SetChecked(false)
			dialog.ShowError(err, window)
			return
		}
		saveConfig()
		debugLog.printf("Debug console enabled")
	}

	// 语言切换回调函数
	languageSelect.OnChanged = func(selected string) {
		var langCode string
		switch selected {
		case "简体中文":
			langCode = "zh-CN"
		case "English":
			langCode = "en"
		default:
			langCode = "zh-CN" // 默认
		}

		// 设置语言
		if err := SetLanguageGlobal(langCode); err != nil {
			appendLog(fmt.Sprintf("切换语言失败: %v", err))
			return
		}

		// 更新UI文本
		updateUITexts()

		// 保存配置
		delayedSaveConfig()

		appendLog(fmt.Sprintf("语言已切换为: %s", selected))
	}

	// 浏览文件夹函数
	browseFolder := func() {
		dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			pathEntry.SetText(uri.Path())
		}, window).Show()
	}

	// 浏览 Cookie 文件函数
	browseCookieFile := func() {
		dialog.NewFileOpen(func(uri fyne.URIReadCloser, err error) {
			if err != nil || uri == nil {
				return
			}
			cookieFileEntry.SetText(uri.URI().Path())
			// 保存配置
			delayedSaveConfig()
		}, window).Show()
	}

	// 为UI组件设置变更监听
	// 下载选项变更监听
	formatSelect.OnChanged = func(selected string) {
		delayedSaveConfig()
	}

	// 下载路径变更监听
	pathEntry.OnChanged = func(text string) {
		delayedSaveConfig()
	}

	// Cookie文件路径变更监听
	cookieFileEntry.OnChanged = func(text string) {
		delayedSaveConfig()
	}

	// Cookie 导入方式选择变化处理
	cookieSelect.OnChanged = func(selected string) {
		switch selected {
		case T("ui.cookie_options.none"):
			cookieFileEntry.Disable()
			browseCookieBtn.Disable()
			appendLog(T("messages.cookie_none"))
		case T("ui.cookie_options.auto"):
			cookieFileEntry.Disable()
			browseCookieBtn.Disable()
			// 检测已安装的浏览器
			browsers := DetectInstalledBrowsers()
			foundBrowser := false
			for _, browser := range browsers {
				if browser.Name != "none" && IsBrowserCookieSupported(browser.Name) {
					appendLog(fmt.Sprintf("Cookie 设置: 自动从 %s 导入", browser.DisplayName))
					foundBrowser = true
					break
				}
			}
			if !foundBrowser {
				appendLog("Cookie 设置: 未找到支持的浏览器，将不使用 Cookie")
			}
		case T("ui.cookie_options.manual"):
			cookieFileEntry.Enable()
			browseCookieBtn.Enable()
			appendLog("Cookie 设置: 手动导入 Cookie 文件")
		}
		// 保存配置
		delayedSaveConfig()
	}

	// 下载工具函数
	downloadTools := func() {
		// 检查是否可以开始工具下载（使用全局状态管理）
		if !canStartDownload("tools") {
			appendLog(T("errors.download_in_progress"))
			return
		}

		appendLog(T("messages.downloading_tools"))
		downloadToolsBtn.Disable()
		downloadBtn.Disable()

		// 在 goroutine 中下载工具，避免阻塞 UI
		go func() {
			// 确保下载完成后重置工具下载状态
			defer func() {
				endDownload("tools")
			}()
			// 下载 yt-dlp 并显示进度
			updateBottomHint("正在下载 yt-dlp...")
			var ytDlpStartTime time.Time
			progressFunc := func(downloaded, total int64) {
				if total > 0 {
					percent := float64(downloaded) / float64(total) * 100
					speed := ""
					if !ytDlpStartTime.IsZero() {
						elapsed := time.Since(ytDlpStartTime)
						if elapsed.Seconds() > 0 {
							speedKB := float64(downloaded) / 1024 / elapsed.Seconds()
							speed = fmt.Sprintf(" (%.1f KB/s)", speedKB)
						}
					}
					updateBottomHint(fmt.Sprintf("正在下载 yt-dlp... %.1f%%%s", percent, speed))
				} else {
					updateBottomHint(fmt.Sprintf("正在下载 yt-dlp... %d bytes", downloaded))
				}
			}

			ytDlpStartTime = time.Now()
			if err := downloadYtDlpWithProgress(progressFunc); err != nil {
				appendLog(fmt.Sprintf("下载 yt-dlp 失败: %v", err))
				updateBottomHint(fmt.Sprintf("下载 yt-dlp 失败: %v", err))
			} else {
				elapsed := time.Since(ytDlpStartTime)
				appendLog("yt-dlp 下载完成")
				updateBottomHint(fmt.Sprintf("yt-dlp 下载完成 (用时: %v)", elapsed.Round(time.Millisecond)))
				// 在非 Windows 系统上添加执行权限
				if platformConfig.OS != "windows" {
					os.Chmod(getToolPath(platformConfig.YtDlpFilename), 0755)
				}
			}

			// 下载 bun
			updateBottomHint("正在下载 bun...")
			var bunStartTime time.Time
			progressFunc = func(downloaded, total int64) {
				if total > 0 {
					percent := float64(downloaded) / float64(total) * 100
					speed := ""
					if !bunStartTime.IsZero() {
						elapsed := time.Since(bunStartTime)
						if elapsed.Seconds() > 0 {
							speedKB := float64(downloaded) / 1024 / elapsed.Seconds()
							speed = fmt.Sprintf(" (%.1f KB/s)", speedKB)
						}
					}
					updateBottomHint(fmt.Sprintf("正在下载 bun... %.1f%%%s", percent, speed))
				} else {
					updateBottomHint(fmt.Sprintf("正在下载 bun... %d bytes", downloaded))
				}
			}

			bunStartTime = time.Now()
			// 使用支持进度的版本下载 bun
			if err := downloadBunWithProgress(progressFunc); err != nil {
				appendLog(fmt.Sprintf("下载 bun 失败: %v", err))
				updateBottomHint(fmt.Sprintf("下载 bun 失败: %v", err))
			} else {
				elapsed := time.Since(bunStartTime)
				appendLog("bun 下载完成")
				updateBottomHint(fmt.Sprintf("bun 下载完成 (用时: %v)", elapsed.Round(time.Millisecond)))
				// 在非 Windows 系统上添加执行权限
				if platformConfig.OS != "windows" {
					os.Chmod(getToolPath(platformConfig.BunFilename), 0755)
				}
			}

			// 在主线程更新 UI
			fyne.Do(func() {
				downloadToolsBtn.Enable()
				downloadBtn.Enable()
				appendLog("工具下载/更新完成")
				// 恢复底部提示为默认提示
				updateBottomHint("提示: 工具在下载时自动检查 | 支持播放列表下载 | 格式: MP4/MKV/音频 | 支持 Cookie 导入(自动/手动) | 点击'下载/更新工具'按钮手动更新")
			})
		}()
	}

	// UI 线程只读取控件快照，文件检查、浏览器检测和子进程均在后台执行。
	startDownload := func(urls []string, downloadPath string, downloadAll bool, absPath string) {
		monitor := activeMonitor.Load()
		cookieOption, cookieFilePath := cookieSelect.Selected, strings.TrimSpace(cookieFileEntry.Text)
		selectedFormat := formatSelect.Selected
		credentials := spotifyOptions
		monitor.setStatus(T("ui.downloading_status"))
		go func() {
			args := []string{}

			// 添加 JavaScript 运行时支持（使用当前目录下的 bun.exe）
			bunPath := getToolPath(platformConfig.BunFilename)
			if _, err := os.Stat(bunPath); err == nil {
				// bun.exe 存在，添加 js-runtimes 参数
				absBunPath, _ := filepath.Abs(bunPath)
				args = append(args, "--js-runtimes", "bun:"+absBunPath)
				appendLog("使用 bun.exe 作为 JavaScript 运行时")
			} else {
				appendLog("警告: bun.exe 未找到，JavaScript 功能可能受限")
			}

			// 根据用户选择的 Cookie 导入方式添加对应参数
			switch cookieOption {
			case T("ui.cookie_options.none"):
				appendLog("Cookie 设置: 不使用 Cookie")

			case T("ui.cookie_options.auto"):
				// 检测已安装的浏览器
				browsers := DetectInstalledBrowsers()
				cookieBrowserAdded := false
				for _, browser := range browsers {
					if browser.Name != "none" && IsBrowserCookieSupported(browser.Name) {
						// 添加浏览器参数
						args = append(args, "--cookies-from-browser", browser.Name)
						appendLog(fmt.Sprintf("Cookie 设置: 自动从 %s 导入", browser.DisplayName))
						cookieBrowserAdded = true
						break // 只使用第一个找到的浏览器
					}
				}
				if !cookieBrowserAdded {
					appendLog("Cookie 设置: 未找到支持的浏览器，将不使用 Cookie")
				}

			case T("ui.cookie_options.manual"):
				if cookieFilePath == "" {
					appendLog("Cookie 设置: 未选择 Cookie 文件，将不使用 Cookie")
				} else {
					// 检查文件是否存在
					if _, err := os.Stat(cookieFilePath); err == nil {
						// 添加 Cookie 文件参数
						args = append(args, "--cookies", cookieFilePath)
						appendLog(fmt.Sprintf("Cookie 设置: 使用 Cookie 文件: %s", cookieFilePath))
					} else {
						appendLog(fmt.Sprintf("Cookie 设置: Cookie 文件不存在: %s，将不使用 Cookie", cookieFilePath))
					}
				}
			}

			switch selectedFormat {
			case T("ui.format_options.mp4"):
				// 使用 -t mp4 快捷方式，相当于 --merge-output-format mp4 --remux-video mp4
				args = append(args, "-t", "mp4")
			case T("ui.format_options.mkv"):
				// 使用 -t mkv 快捷方式，相当于 --merge-output-format mkv --remux-video mkv
				args = append(args, "-t", "mkv")
			case T("ui.format_options.audio"):
				args = append(args, "-f", "bestaudio", "--extract-audio", "--audio-format", "mp3")
			}

			// 如果是播放列表且用户选择下载全部，添加播放列表参数
			if downloadAll && containsPlaylistURL(urls) {
				args = append(args, "--yes-playlist", "--no-flat-playlist")
			} else if containsPlaylistURL(urls) {
				// 如果是播放列表但用户选择只下载单个视频
				args = append(args, "--no-playlist")
			}

			// 添加输出路径参数
			outputTemplate := filepath.Join(downloadPath, "%(title)s.%(ext)s")
			args = append(args, "-o", outputTemplate)
			if debugLog.enabled() {
				args = append(args, "--verbose")
			}

			args = append(args, "--no-abort-on-error")
			confirmLimited := func(count int) bool {
				answer := make(chan bool, 1)
				monitor.setStatus(T("spotify.awaiting_confirmation"))
				fyne.Do(func() {
					monitor.window.Show()
					confirm := dialog.NewConfirm(T("spotify.limited_title"), fmt.Sprintf(T("spotify.limited_message"), count), func(proceed bool) { answer <- proceed }, monitor.window)
					confirm.SetConfirmText(T("spotify.download_available"))
					confirm.SetDismissText(T("spotify.skip"))
					confirm.Show()
				})
				return <-answer
			}
			report := runSpotifyDownloadQueue(absPath, args, urls, monitor, credentials, confirmLimited)
			fyne.Do(func() {
				endDownload("video")
				downloadBtn.SetText(T("ui.download"))
				downloadToolsBtn.Enable()
				formatSelect.Enable()
				browseBtn.Enable()
				languageSelect.Enable()
				spotifySettingsBtn.Enable()
				if report.Failures > 0 {
					monitor.finish(fmt.Sprintf(T("ui.finished_errors"), report.Failures, report.Total))
					return
				}
				status := T("messages.download_complete")
				if report.Limited {
					status += " " + T("spotify.limited_complete")
				}
				monitor.finish(status)
				message := fmt.Sprintf(T("messages.file_saved"), downloadPath)
				if downloadAll {
					message = fmt.Sprintf(T("messages.playlist_saved"), downloadPath)
				}
				confirm := dialog.NewConfirm(T("messages.download_complete"), message, func(open bool) {
					if open {
						if err := openFolder(downloadPath); err != nil {
							monitor.log(err.Error())
						}
					}
				}, monitor.window)
				confirm.SetConfirmText(T("messages.open"))
				confirm.SetDismissText(T("messages.cancel"))
				confirm.Show()
			})
		}()
	}

	// 下载函数
	downloadVideo := func() {
		// 检查是否可以开始视频下载（使用全局状态管理）
		if !canStartDownload("video") {
			if monitor := activeMonitor.Load(); monitor != nil {
				monitor.window.Show()
			}
			return
		}

		urls, invalidLine, parseErr := parseDownloadURLs(urlEntry.Text)
		if parseErr != nil {
			endDownload("video")
			dialog.ShowInformation(T("ui.download"), fmt.Sprintf(T("errors.invalid_url_line"), invalidLine), window)
			return
		}
		if len(urls) == 0 {
			endDownload("video")
			dialog.ShowInformation(T("ui.download"), T("errors.no_url"), window)
			return
		}

		downloadPath := strings.TrimSpace(pathEntry.Text)
		if downloadPath == "" {
			downloadPath = defaultPath
			pathEntry.SetText(downloadPath)
		}

		monitor := newDownloadMonitor(myApp, urls)
		monitor.begin(urls[0], 0, len(urls))
		monitor.setStatus(T("messages.checking_tools"))
		activeMonitor.Store(monitor)
		downloadBtn.SetText(T("ui.view_progress"))
		languageSelect.Disable()
		spotifySettingsBtn.Disable()

		// 先让 UI 呈现准备状态，再在后台处理网络、目录和解压操作。
		prepare := func(downloadAll bool) {
			downloadToolsBtn.Disable()
			formatSelect.Disable()
			browseBtn.Disable()
			languageSelect.Disable()
			progressFormat := T("messages.download_progress")
			bytesFormat := T("messages.download_bytes")
			failureText := T("messages.preparation_failed")
			appendLog(T("messages.checking_tools"))
			go func() {
				var lastUpdate time.Time
				progress := func(tool string, downloaded, total int64) {
					// 限制 UI 更新频率，避免每个网络数据块都排入主线程。
					if downloaded != 0 && downloaded != total && time.Since(lastUpdate) < 100*time.Millisecond {
						return
					}
					lastUpdate = time.Now()
					msg := fmt.Sprintf(bytesFormat, tool, downloaded)
					if total > 0 {
						msg = fmt.Sprintf(progressFormat, tool, float64(downloaded)*100/float64(total), "")
					}
					monitor.setStatus(msg)
				}
				prepErr := os.MkdirAll(downloadPath, 0755)
				if prepErr == nil && !checkAndDownloadTools(appendLog, progress) {
					prepErr = fmt.Errorf("%s", failureText)
				}
				absPath, pathErr := filepath.Abs(getToolPath(platformConfig.YtDlpFilename))
				if prepErr == nil {
					prepErr = pathErr
				}
				fyne.Do(func() {
					if prepErr != nil {
						languageSelect.Enable()
						spotifySettingsBtn.Enable()
						downloadToolsBtn.Enable()
						downloadBtn.SetText(T("ui.download"))
						monitor.finish(failureText)
						endDownload("video")
						downloadBtn.Enable()
						formatSelect.Enable()
						browseBtn.Enable()
						appendLog(prepErr.Error())
						failure := dialog.NewInformation(T("messages.preparation_failure_title"), failureText, monitor.window)
						failure.SetDismissText(T("messages.ok"))
						failure.Show()
						return
					}
					startDownload(urls, downloadPath, downloadAll, absPath)
				})
			}()
		}

		// 检查是否为播放列表
		isPlaylist := containsPlaylistURL(urls)
		if isPlaylist {
			// 显示播放列表确认对话框
			confirm := dialog.NewConfirm(T("messages.playlist_title"),
				T("messages.playlist_detected"),
				func(downloadAll bool) {
					// 用户选择后开始下载
					prepare(downloadAll)
				}, monitor.window)
			confirm.SetConfirmText(T("messages.playlist_all"))
			confirm.SetDismissText(T("messages.playlist_single"))
			confirm.Show()
		} else {
			// 单个视频直接开始下载
			prepare(false)
		}
	}

	// 设置按钮点击事件
	downloadBtn.OnTapped = downloadVideo
	browseBtn.OnTapped = browseFolder
	browseCookieBtn.OnTapped = browseCookieFile
	downloadToolsBtn.OnTapped = downloadTools

	// 标签变量已经在前面定义，这里只需要赋值 - 使用翻译函数
	titleLabel = widget.NewLabelWithStyle(T("app.title"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	urlLabel = widget.NewLabel(T("ui.url_label"))
	pathLabel = widget.NewLabel(T("ui.path_label"))
	formatLabel = widget.NewLabel(T("ui.format_label"))
	cookieLabel = widget.NewLabel(T("ui.cookie_label"))
	languageLabel = widget.NewLabel(T("ui.language_label"))
	helpTitleLabel = widget.NewLabelWithStyle(T("help.title"), fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	// 创建左侧控制面板
	leftPanel := container.NewVBox(
		titleLabel,
		widget.NewSeparator(),
		urlLabel,
		urlEntry,
		pathLabel,
		container.NewBorder(nil, nil, nil, browseBtn, pathEntry),
		formatLabel,
		formatSelect,
		cookieLabel,
		cookieSelect,
		container.NewBorder(nil, nil, nil, browseCookieBtn, cookieFileEntry),
		languageLabel,
		languageSelect,
		debugConsoleCheck,
		spotifySettingsBtn,
		container.NewHBox(
			downloadBtn,
			downloadToolsBtn,
		),
	)

	// 创建右侧面板：上半部分帮助信息（固定高度），下半部分日志

	// 右侧面板：使用VBox布局确保控件充分利用宽度
	// 创建帮助信息区域（固定高度）
	helpArea := container.NewBorder(
		helpTitleLabel,
		nil, nil, nil,
		helpText, // 使用MultiLineEntry，已设置10行高度
	)

	rightPanel := helpArea

	// 主布局：强制左右各占50%宽度（左侧控制面板，右侧信息面板），底部小提示
	mainSplit := container.NewHSplit(
		leftPanel,
		rightPanel,
	)
	// 强制设置分割位置为0.5（各占50%）
	mainSplit.SetOffset(0.5)

	content := container.NewBorder(
		nil,        // 顶部
		bottomHint, // 底部（小提示）
		nil,        // 左边
		nil,        // 右边
		mainSplit,  // 中间（左右分割面板）
	)

	// 滚动容器隔离内容的最小尺寸：切换语言或增大字体时，内容可滚动，
	// 不会通过 Fyne 的最小尺寸计算强制扩大固定窗口。
	window.SetContent(container.NewScroll(content))
	window.Resize(fyne.NewSize(1000, 700))
	window.SetFixedSize(true)

	appendLog(T("messages.showing_window"))

	// 显示窗口并运行主循环
	window.ShowAndRun()
}
