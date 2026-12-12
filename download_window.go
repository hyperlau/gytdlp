package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// 日志保持只读，但使用正常前景色，避免禁用控件的浅灰文字导致对比度不足。
// 仅覆盖日志区域；浅色主题使用深色字，深色主题使用浅色字。
type readableLogTheme struct{ fyne.Theme }

func (t readableLogTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameDisabled {
		name = theme.ColorNameForeground
	}
	// 每次取当前应用主题，确保已打开的日志窗口也跟随手动切换。
	base := t.Theme
	if app := fyne.CurrentApp(); app != nil && app.Settings().Theme() != nil {
		base = app.Settings().Theme()
	}
	return base.Color(name, variant)
}

// 下载协程只写状态，UI 每 200ms 合并刷新一次，隐藏详情时不渲染日志。
type downloadMonitor struct {
	mu                        sync.Mutex
	window                    fyne.Window
	url, status               string
	current, overall          float64
	index, total, item, items int
	lines                     []string
	dirty, done               bool
}

func (m *downloadMonitor) log(line string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lines = append(m.lines, line)
	if len(m.lines) > 1000 {
		m.lines = append([]string(nil), m.lines[len(m.lines)-1000:]...)
	}
	m.dirty = true
}

func (m *downloadMonitor) begin(url string, index, total int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.url, m.index, m.total, m.current = url, index, total, 0
	m.item, m.items = 1, 1
	m.overall = float64(index) / float64(total)
}

func (m *downloadMonitor) setStatus(status string) { m.mu.Lock(); m.status = status; m.mu.Unlock() }

// 解析 yt-dlp 的机器可读输出，避免依赖普通日志中的本地化文本。
func (m *downloadMonitor) consume(line string) bool {
	if strings.HasPrefix(line, "GYTDLP_ITEM:") {
		parts := strings.SplitN(strings.TrimPrefix(line, "GYTDLP_ITEM:"), ":", 3)
		if len(parts) == 3 {
			m.mu.Lock()
			defer m.mu.Unlock()
			var item, items int
			fmt.Sscanf(parts[0], "%d", &item)
			fmt.Sscanf(parts[1], "%d", &items)
			if item > 0 && items >= item {
				m.item, m.items = item, items
			}
			if strings.HasPrefix(parts[2], "http") {
				m.url = parts[2]
			}
		}
		return true
	}
	if !strings.HasPrefix(line, "GYTDLP_PROGRESS:") {
		return false
	}
	var p struct {
		Downloaded float64 `json:"downloaded_bytes"`
		Total      float64 `json:"total_bytes"`
		Estimate   float64 `json:"total_bytes_estimate"`
	}
	if json.Unmarshal([]byte(strings.TrimPrefix(line, "GYTDLP_PROGRESS:")), &p) != nil {
		return true
	}
	total := p.Total
	if total <= 0 {
		total = p.Estimate
	}
	if total <= 0 {
		return true
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	fraction := max(0, min(.99, p.Downloaded/total))
	// 对播放列表，每首歌曲分摊当前输入 URL 的进度；完成转换前保留最后 1%。
	m.current = max(m.current, (float64(m.item-1)+fraction)/float64(m.items))
	m.overall = (float64(m.index) + m.current) / float64(m.total)
	return true
}

func (m *downloadMonitor) finishURL() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.current = 1
	m.overall = float64(m.index+1) / float64(m.total)
}

func (m *downloadMonitor) finish(status string) {
	m.mu.Lock()
	m.status = status
	m.done = true
	m.mu.Unlock()
}

func newDownloadMonitor(app fyne.App, urls []string) *downloadMonitor {
	m := &downloadMonitor{window: app.NewWindow(T("ui.download_window")), total: len(urls)}
	m.window.SetIcon(appIcon)
	currentURL := widget.NewLabel(urls[0])
	currentURL.Wrapping = fyne.TextWrapWord
	status := widget.NewLabel(T("messages.checking_tools"))
	status.Wrapping = fyne.TextWrapWord
	current, overall := widget.NewProgressBar(), widget.NewProgressBar()
	logs := widget.NewMultiLineEntry()
	logs.Disable()
	logs.Wrapping = fyne.TextWrapWord
	logScroll := container.NewScroll(container.NewThemeOverride(logs, readableLogTheme{Theme: theme.Current()}))
	details := container.NewBorder(widget.NewLabel(T("ui.log_title")), nil, nil, nil, logScroll)
	details.Hide()
	expanded := false
	var toggle *widget.Button
	toggle = widget.NewButtonWithIcon(T("ui.expand_details"), theme.NavigateNextIcon(), func() {
		expanded = !expanded
		if expanded {
			details.Show()
			toggle.SetIcon(theme.MenuDropDownIcon())
			toggle.SetText(T("ui.collapse_details"))
			m.window.Resize(fyne.NewSize(760, 640))
			m.mu.Lock()
			m.dirty = true
			m.mu.Unlock()
		} else {
			details.Hide()
			toggle.SetIcon(theme.NavigateNextIcon())
			toggle.SetText(T("ui.expand_details"))
			m.window.Resize(fyne.NewSize(760, 330))
		}
	})
	header := container.NewVBox(widget.NewLabel(T("ui.current_url")), currentURL, status, widget.NewLabel(T("ui.current_progress")), current, widget.NewLabel(T("ui.overall_progress")), overall, toggle)
	m.window.SetContent(container.NewBorder(header, nil, nil, nil, details))
	m.window.Resize(fyne.NewSize(760, 330))
	stop := make(chan struct{})
	m.window.SetOnClosed(func() { close(stop) })
	// 关闭运行中的进度窗口仅隐藏窗口，点击主窗口下载按钮可重新显示。
	m.window.SetCloseIntercept(func() {
		m.mu.Lock()
		done := m.done
		m.mu.Unlock()
		if done {
			m.window.SetCloseIntercept(nil)
			m.window.Close()
		} else {
			m.window.Hide()
		}
	})
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		var lastLogRefresh time.Time
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				fyne.Do(func() {
					select {
					case <-stop:
						return
					default:
					}
					m.mu.Lock()
					u, s, c, o := m.url, m.status, m.current, m.overall
					text := ""
					// 进度每 200ms 刷新；较昂贵的日志排版最多每秒一次。
					render := expanded && m.dirty && time.Since(lastLogRefresh) >= time.Second
					if render {
						text = strings.Join(m.lines, "\n")
						m.dirty = false
						lastLogRefresh = time.Now()
					}
					m.mu.Unlock()
					if u != "" && currentURL.Text != u {
						currentURL.SetText(u)
					}
					if status.Text != s {
						status.SetText(s)
					}
					if current.Value != c {
						current.SetValue(c)
					}
					if overall.Value != o {
						overall.SetValue(o)
					}
					if render {
						logs.SetText(text)
						logScroll.ScrollToBottom()
					}
				})
			}
		}
	}()
	m.window.Show()
	return m
}
