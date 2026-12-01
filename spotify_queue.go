package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

type downloadTask struct {
	URL  string
	Song *spotifyTrack
	Err  error
}
type downloadReport struct {
	Failures, Total int
	Limited         bool
}

// 先展开所有 Spotify 列表，再按歌曲数量计算全局进度；混合输入保持原始顺序。
func runSpotifyDownloadQueue(path string, options, urls []string, monitor *downloadMonitor, credentials spotifyCredentials, confirmLimited func(int) bool) downloadReport {
	resolver := newSpotifyResolver(credentials)
	tasks, limited := buildDownloadTasks(urls, monitor, resolver, confirmLimited)
	return downloadReport{Failures: runDownloadTasks(path, options, tasks, monitor), Total: len(tasks), Limited: limited}
}

func buildDownloadTasks(urls []string, monitor *downloadMonitor, resolver *spotifyResolver, confirmLimited func(int) bool) ([]downloadTask, bool) {
	tasks := []downloadTask{}
	limited := false
	for _, raw := range urls {
		_, _, recognized, err := spotifyLink(raw)
		if !recognized {
			tasks = append(tasks, downloadTask{URL: raw})
			continue
		}
		monitor.setStatus(T("spotify.resolving"))
		monitor.log(raw)
		collection := spotifyCollection{}
		if err == nil {
			collection, err = resolver.resolve(context.Background(), raw)
		}
		if err != nil {
			tasks = append(tasks, downloadTask{URL: raw, Err: err})
			continue
		}
		if collection.MayBeTruncated {
			if !confirmLimited(len(collection.Tracks)) {
				tasks = append(tasks, downloadTask{URL: raw, Err: fmt.Errorf("%s", T("spotify.skipped_list"))})
				continue
			}
			limited = true
		}
		monitor.log(fmt.Sprintf(T("spotify.found_tracks"), len(collection.Tracks)))
		if collection.Skipped > 0 {
			monitor.log(fmt.Sprintf(T("spotify.skipped_tracks"), collection.Skipped))
		}
		for _, song := range collection.Tracks {
			tasks = append(tasks, downloadTask{URL: song.URL, Song: &song})
		}
	}
	return tasks, limited
}

// yt-dlp 会展开输出模板中的 %，Spotify 标题内的 % 必须转义为 %%。
func spotifyOutputTemplate(options []string, song spotifyTrack) string {
	directory := "."
	for i := 0; i+1 < len(options); i++ {
		if options[i] == "-o" {
			directory = filepath.Dir(options[i+1])
		}
	}
	name := song.Artist + " - " + song.Name
	name = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, name)
	name = strings.TrimRight(strings.TrimSpace(name), ". ")
	characters := []rune(name)
	if len(characters) > 150 {
		name = string(characters[:150])
	}
	// 空标题使用固定名称。
	if name == "" {
		name = "Spotify"
	}
	return filepath.Join(directory, strings.ReplaceAll(name, "%", "%%")+".%(ext)s")
}
