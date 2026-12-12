package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

type youtubeCandidate struct {
	ID, Title, URL, Uploader, Channel string
	WebpageURL                        string `json:"webpage_url"`
	Duration                          float64
}

// 统一大小写、重音和标点，保留中文等 Unicode 字符。
func musicWords(text string) []string {
	text = norm.NFD.String(strings.ToLower(text))
	text = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, text)
	return strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func wordCoverage(wanted, actual string) float64 {
	words := musicWords(wanted)
	if len(words) == 0 {
		return 0
	}
	got := map[string]bool{}
	for _, word := range musicWords(actual) {
		got[word] = true
	}
	hits := 0
	for _, word := range words {
		if got[word] {
			hits++
		}
	}
	return float64(hits) / float64(len(words))
}

func candidateScore(song spotifyTrack, candidate youtubeCandidate) float64 {
	title := wordCoverage(cleanSongTitle(song.Name), candidate.Title)
	artist := wordCoverage(strings.Split(song.Artist, ", ")[0], candidate.Title+" "+candidate.Uploader+" "+candidate.Channel)
	if title < .5 || artist < .5 {
		return 0
	}
	duration := .5
	if song.Duration > 0 && candidate.Duration > 0 {
		difference := math.Abs(candidate.Duration - song.Duration)
		if difference > math.Max(30, song.Duration*.2) {
			return 0
		}
		duration = math.Max(0, 1-difference/math.Max(15, song.Duration*.1))
	}
	score := .6*title + .25*artist + .15*duration
	original := " " + strings.Join(musicWords(song.Name+" "+song.Artist), " ") + " "
	actual := " " + strings.Join(musicWords(candidate.Title), " ") + " "
	for _, variant := range []string{"live", "remix", "cover", "karaoke", "instrumental", "sped", "slowed"} {
		if strings.Contains(actual, " "+variant+" ") && !strings.Contains(original, " "+variant+" ") {
			// Spotify 原曲未标注此版本时，宁可报告无匹配，也不自动下载翻唱等版本。
			return 0
		}
	}
	return score
}

var youtubeID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
var remasterSuffix = regexp.MustCompile(`(?i)\s*[-(]\s*(?:\d{4}\s*)?remaster(?:ed)?(?:\s*\d{4})?\)?\s*$`)

func cleanSongTitle(title string) string {
	return strings.TrimSpace(remasterSuffix.ReplaceAllString(title, ""))
}

func chooseYouTubeMatch(song spotifyTrack, candidates []youtubeCandidate) (string, string, error) {
	bestScore := .6
	var best *youtubeCandidate
	for i := range candidates {
		candidate := &candidates[i]
		// 搜索结果必须有合法 YouTube 视频 ID；不会执行搜索输出提供的任意 URL。
		if !youtubeID.MatchString(candidate.ID) {
			continue
		}
		if score := candidateScore(song, *candidate); score > bestScore {
			bestScore = score
			best = candidate
		}
	}
	if best == nil {
		return "", "", fmt.Errorf(T("spotify.no_match"), song.Artist+" - "+song.Name)
	}
	return "https://www.youtube.com/watch?v=" + best.ID, best.Title, nil
}

// 搜索只获取候选元数据；选定后由原下载队列执行真正的下载。
func searchSpotifyTrack(path string, options []string, song spotifyTrack, logFunc func(string)) (string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	args := append([]string(nil), options...)
	// 搜索结果的 stdout 保留为 JSON；stderr 的诊断、警告和错误实时写入下载日志。
	args = append(args, "--ignore-config", "--flat-playlist", "--skip-download", "--dump-single-json", "--quiet", "--verbose", "--no-colors", "--encoding", "utf-8", "--yes-playlist", "--", "ytsearch5:"+song.Artist+" "+song.Name+" official audio")
	cmd := exec.CommandContext(ctx, path, args...)
	hideCommandWindow(cmd)
	cmd.Env = append(os.Environ(), "PYTHON_KEYRING_BACKEND=keyring.backends.null.Keyring")
	var output bytes.Buffer
	cmd.Stdout = &output
	stderr, err := cmd.StderrPipe()
	if err != nil {
		if logFunc != nil {
			logFunc(err.Error())
		}
		return "", "", fmt.Errorf("%s", T("spotify.search_failed"))
	}
	if err = cmd.Start(); err != nil {
		stderr.Close()
		if logFunc != nil {
			logFunc(err.Error())
		}
		return "", "", fmt.Errorf("%s", T("spotify.search_failed"))
	}
	scanner := bufio.NewScanner(stderr)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		debugLog.printf("%s", line)
		if logFunc != nil {
			logFunc(line)
		}
	}
	if err := scanner.Err(); err != nil && logFunc != nil {
		logFunc(err.Error())
	}
	if err = cmd.Wait(); err != nil {
		if logFunc != nil {
			logFunc(err.Error())
		}
		return "", "", fmt.Errorf("%s", T("spotify.search_failed"))
	}
	var result struct{ Entries []youtubeCandidate }
	if json.Unmarshal(output.Bytes(), &result) != nil {
		return "", "", fmt.Errorf("%s", T("spotify.search_failed"))
	}
	return chooseYouTubeMatch(song, result.Entries)
}
