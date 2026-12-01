package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
)

// 每个输入 URL 独立运行 yt-dlp，使当前任务和全局进度有明确边界。
func runDownloadQueue(path string, options, urls []string, monitor *downloadMonitor) int {
	tasks := make([]downloadTask, len(urls))
	for i, url := range urls {
		tasks[i] = downloadTask{URL: url}
	}
	return runDownloadTasks(path, options, tasks, monitor)
}

func runDownloadTasks(path string, options []string, tasks []downloadTask, monitor *downloadMonitor) int {
	failures := 0
	failedURLs := []string{}
	seenFailures := map[string]bool{}
	// 保留可重新粘贴到输入框的原始链接；Spotify 歌曲失败时记录 Spotify 链接。
	recordFailure := func(url string) {
		failures++
		if !seenFailures[url] {
			seenFailures[url] = true
			failedURLs = append(failedURLs, url)
		}
	}
	for index, task := range tasks {
		monitor.begin(task.URL, index, len(tasks))
		monitor.log(fmt.Sprintf("[%d/%d] %s", index+1, len(tasks), task.URL))
		if task.Err != nil {
			monitor.log(task.Err.Error())
			recordFailure(task.URL)
			monitor.finishURL()
			continue
		}
		url := task.URL
		args := append([]string(nil), options...)
		if task.Song != nil {
			monitor.setStatus(fmt.Sprintf(T("spotify.searching"), task.Song.Artist+" - "+task.Song.Name))
			matched, title, err := searchSpotifyTrack(path, options, *task.Song)
			if err != nil {
				monitor.log(err.Error())
				recordFailure(task.URL)
				monitor.finishURL()
				continue
			}
			url = matched
			monitor.log(fmt.Sprintf(T("spotify.matched"), title, matched))
			args = append(args, "--no-playlist", "-o", spotifyOutputTemplate(options, *task.Song))
		}
		monitor.setStatus(T("ui.downloading_status"))
		args = append(args, "--newline", "--progress", "--progress-delta", "0.2", "--progress-template", "download:GYTDLP_PROGRESS:%(progress)j", "--print", "before_dl:GYTDLP_ITEM:%(playlist_index)s:%(n_entries)s:%(webpage_url)s", "--no-simulate", "--", url)
		cmd := exec.Command(path, args...)
		hideCommandWindow(cmd)
		cmd.Env = append(os.Environ(), "PYTHON_KEYRING_BACKEND=keyring.backends.null.Keyring")
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			monitor.log(err.Error())
			recordFailure(task.URL)
			monitor.finishURL()
			continue
		}
		stderr, err := cmd.StderrPipe()
		if err != nil {
			stdout.Close()
			monitor.log(err.Error())
			recordFailure(task.URL)
			monitor.finishURL()
			continue
		}
		if err = cmd.Start(); err != nil {
			stdout.Close()
			stderr.Close()
			monitor.log(err.Error())
			recordFailure(task.URL)
			monitor.finishURL()
			continue
		}
		var readers sync.WaitGroup
		readers.Add(2)
		read := func(scanner *bufio.Scanner) {
			defer readers.Done()
			scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
			for scanner.Scan() {
				line := scanner.Text()
				if !monitor.consume(line) {
					debugLog.printf("%s", line)
					monitor.log(line)
				}
			}
			if err := scanner.Err(); err != nil {
				monitor.log(err.Error())
			}
		}
		go read(bufio.NewScanner(stdout))
		go read(bufio.NewScanner(stderr))
		readers.Wait()
		if err = cmd.Wait(); err != nil {
			recordFailure(task.URL)
			monitor.log(err.Error())
		}
		monitor.finishURL()
	}
	if len(failedURLs) > 0 {
		// 整个汇总作为一个缓冲条目追加，避免超过日志行数上限时丢失部分失败链接。
		summary := fmt.Sprintf(T("messages.failed_urls"), len(failedURLs)) + "\n" + strings.Join(failedURLs, "\n")
		monitor.log("\n" + summary)
		debugLog.printf("%s", summary)
	}
	return failures
}
