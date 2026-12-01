package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testSpotifyTrackID = "4uLU6hMCjMI75M1A2tKUQC"
const testSpotifyPlaylistID = "37i9dQZF1DWXRqgorJj26U"

func TestSpotifyLinks(t *testing.T) {
	for _, prefix := range []string{"", "intl-zh/", "embed/"} {
		kind, id, recognized, err := spotifyLink("https://open.spotify.com/" + prefix + "track/" + testSpotifyTrackID + "?si=example")
		if err != nil || !recognized || kind != "track" || id != testSpotifyTrackID {
			t.Fatal("share link not recognized")
		}
	}
	for _, link := range []string{"https://open.spotify.com/album/" + testSpotifyTrackID, "https://open.spotify.com/playlist/short"} {
		_, _, recognized, err := spotifyLink(link)
		if !recognized || err == nil {
			t.Fatal("unsupported Spotify link accepted")
		}
	}
	if _, _, recognized, _ := spotifyLink("https://open.spotify.com.evil.test/track/" + testSpotifyTrackID); recognized {
		t.Fatal("wrong domain accepted")
	}
	if containsPlaylistURL([]string{"https://open.spotify.com/playlist/" + testSpotifyPlaylistID}) {
		t.Fatal("Spotify must not use YouTube playlist choice")
	}
}

func embedFixture(entity any) []byte {
	data, _ := json.Marshal(map[string]any{"props": map[string]any{"pageProps": map[string]any{"state": map[string]any{"data": map[string]any{"entity": entity}}}}})
	return []byte("<html><script type='application/json' id='__NEXT_DATA__'>" + string(data) + "</script></html>")
}

func TestSpotifyPublicMetadata(t *testing.T) {
	entity := map[string]any{"type": "track", "id": testSpotifyTrackID, "name": "Never Gonna Give You Up", "duration": 213573, "artists": []any{map[string]any{"name": "Rick Astley"}}}
	data := embedFixture(entity)
	result, err := parseSpotifyEmbed(data, "track", testSpotifyTrackID)
	if err != nil || len(result.Tracks) != 1 || result.Tracks[0].Artist != "Rick Astley" || result.Tracks[0].Duration != 213.573 {
		t.Fatalf("track = %+v, %v", result, err)
	}
	tracks := []any{}
	for i := 0; i < 100; i++ {
		tracks = append(tracks, map[string]any{"uri": "spotify:track:" + testSpotifyTrackID, "title": "Song", "subtitle": "Artist", "duration": 200000})
	}
	tracks = append(tracks, map[string]any{"uri": "spotify:local:example", "title": "Local"})
	result, err = parseSpotifyEmbed(embedFixture(map[string]any{"type": "playlist", "id": testSpotifyPlaylistID, "trackList": tracks}), "playlist", testSpotifyPlaylistID)
	if err != nil || !result.MayBeTruncated || result.Skipped != 1 || len(result.Tracks) != 100 {
		t.Fatalf("playlist = %+v, %v", result, err)
	}
	for _, invalid := range [][]byte{[]byte("<html>Page not available</html>"), embedFixture(map[string]any{"type": "playlist", "id": testSpotifyPlaylistID, "trackList": []any{}})} {
		if _, err := parseSpotifyEmbed(invalid, "playlist", testSpotifyPlaylistID); err == nil {
			t.Fatal("unavailable playlist accepted")
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embed/track/"+testSpotifyTrackID {
			t.Errorf("wrong embed path: %s", r.URL.Path)
		}
		w.Write(data)
	}))
	defer server.Close()
	resolver := newSpotifyResolver(spotifyCredentials{})
	resolver.embedBase = server.URL + "/embed"
	if _, err := resolver.resolve(context.Background(), "https://open.spotify.com/track/"+testSpotifyTrackID); err != nil {
		t.Fatal(err)
	}
}

func TestSpotifyAPIPagination(t *testing.T) {
	calls := 0
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("missing authorization")
		}
		track := map[string]any{"id": testSpotifyTrackID, "type": "track", "name": "Song", "duration_ms": 200000, "artists": []any{map[string]any{"name": "Artist"}}}
		if r.URL.Query().Get("offset") == "50" {
			json.NewEncoder(w).Encode(map[string]any{"next": nil, "items": []any{map[string]any{"track": track}, map[string]any{"item": nil}}})
		} else {
			json.NewEncoder(w).Encode(map[string]any{"next": server.URL + "/v1/playlists/" + testSpotifyPlaylistID + "/items?offset=50", "items": []any{map[string]any{"item": track}}})
		}
	}))
	defer server.Close()
	resolver := newSpotifyResolver(spotifyCredentials{AccessToken: "test-token"})
	resolver.apiBase = server.URL + "/v1"
	result, err := resolver.resolve(context.Background(), "https://open.spotify.com/playlist/"+testSpotifyPlaylistID)
	if err != nil || calls != 2 || len(result.Tracks) != 2 || result.Skipped != 1 || result.MayBeTruncated {
		t.Fatalf("pagination: %+v, %v, calls=%d", result, err, calls)
	}
	if _, err := resolver.apiGet(context.Background(), "https://attacker.test/data"); err == nil {
		t.Fatal("external pagination allowed")
	}
}

func TestSpotifyAPIFailureDoesNotReturnPartialList(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("offset") != "" {
			http.Error(w, "do not echo token", http.StatusForbidden)
			return
		}
		fmt.Fprintf(w, `{"next":%q,"items":[{"item":{"id":%q,"name":"Song","artists":[{"name":"Artist"}]}}]}`, server.URL+"/v1/playlist/items?offset=50", testSpotifyTrackID)
	}))
	defer server.Close()
	resolver := newSpotifyResolver(spotifyCredentials{AccessToken: "secret-test-token"})
	resolver.apiBase = server.URL + "/v1"
	result, err := resolver.resolve(context.Background(), "https://open.spotify.com/playlist/"+testSpotifyPlaylistID)
	if err == nil || len(result.Tracks) != 0 || strings.Contains(err.Error(), "secret-test-token") {
		t.Fatal("partial list or secret escaped")
	}
}

func TestYouTubeMatching(t *testing.T) {
	song := spotifyTrack{Name: "Never Gonna Give You Up", Artist: "Rick Astley", Duration: 213}
	candidates := []youtubeCandidate{
		{ID: "aaaaaaaaaaa", Title: "Rick Astley - Never Gonna Give You Up Live", Duration: 213},
		{ID: "bbbbbbbbbbb", Title: "Other Singer - Never Gonna Give You Up", Duration: 213},
		{ID: "ccccccccccc", Title: "Rick Astley - Never Gonna Give You Up (Official Video)", Duration: 213},
	}
	url, _, err := chooseYouTubeMatch(song, candidates)
	if err != nil || !strings.HasSuffix(url, "ccccccccccc") {
		t.Fatalf("selected %s: %v", url, err)
	}
	if _, _, err := chooseYouTubeMatch(song, candidates[:2]); err == nil {
		t.Fatal("weak match downloaded")
	}
	if wordCoverage("Beyoncé", "BEYONCE") != 1 {
		t.Fatal("accent normalization failed")
	}
	song = spotifyTrack{Name: "Dreams - 2004 Remaster", Artist: "Fleetwood Mac", Duration: 257}
	if candidateScore(song, youtubeCandidate{Title: "Fleetwood Mac - Dreams", Duration: 258}) < .9 {
		t.Fatal("remaster suffix rejected correct song")
	}
	song = spotifyTrack{Name: "晴天", Artist: "周杰伦", Duration: 269}
	if candidateScore(song, youtubeCandidate{Title: "周杰伦 - 晴天", Duration: 269}) != 1 {
		t.Fatal("Chinese match failed")
	}
}

func TestSpotifyOutputFilename(t *testing.T) {
	output := spotifyOutputTemplate([]string{"-o", filepath.Join("downloads", "%(title)s.%(ext)s")}, spotifyTrack{Artist: "Artist", Name: "100% <Song>/../test"})
	if filepath.Dir(output) != "downloads" || !strings.Contains(output, "100%%") || strings.ContainsAny(filepath.Base(output), "<>/") {
		t.Fatalf("unsafe filename: %s", output)
	}
}

func TestSpotifyQueueExpansionAndLimitConfirmation(t *testing.T) {
	tracks := []any{}
	for i := 0; i < 100; i++ {
		tracks = append(tracks, map[string]any{"uri": "spotify:track:" + testSpotifyTrackID, "title": fmt.Sprintf("Song %d", i), "subtitle": "Artist"})
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(embedFixture(map[string]any{"type": "playlist", "id": testSpotifyPlaylistID, "trackList": tracks}))
	}))
	defer server.Close()
	resolver := newSpotifyResolver(spotifyCredentials{})
	resolver.embedBase = server.URL + "/embed"
	urls := []string{"https://youtu.be/direct", "https://open.spotify.com/playlist/" + testSpotifyPlaylistID, "https://open.spotify.com/album/" + testSpotifyTrackID}
	prompted := 0
	tasks, limited := buildDownloadTasks(urls, &downloadMonitor{}, resolver, func(count int) bool { prompted = count; return true })
	if !limited || prompted != 100 || len(tasks) != 102 || tasks[0].Song != nil || tasks[1].Song.Name != "Song 0" || tasks[100].Song.Name != "Song 99" || tasks[101].Err == nil {
		t.Fatal("mixed queue expansion failed")
	}
	tasks, limited = buildDownloadTasks(urls, &downloadMonitor{}, resolver, func(count int) bool { return false })
	if limited || len(tasks) != 3 || tasks[1].Err == nil {
		t.Fatal("rejected partial list must not download")
	}
}

func TestSpotifyProcess(t *testing.T) {
	if os.Getenv("GYTDLP_SPOTIFY_PROCESS") != "1" {
		return
	}
	if strings.Contains(strings.Join(os.Args, " "), "--dump-single-json") {
		fmt.Println(`{"entries":[{"id":"ccccccccccc","title":"Artist - Song","duration":200}]}`)
	} else {
		fmt.Println(`GYTDLP_PROGRESS:{"downloaded_bytes":100,"total_bytes":100}`)
		fmt.Println("downloaded: " + os.Args[len(os.Args)-1])
	}
	os.Exit(0)
}

func TestSpotifySearchToDownloadAndContinue(t *testing.T) {
	t.Setenv("GYTDLP_SPOTIFY_PROCESS", "1")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	monitor := &downloadMonitor{}
	tasks := []downloadTask{
		{URL: "https://open.spotify.com/track/" + testSpotifyTrackID, Song: &spotifyTrack{Name: "Song", Artist: "Artist", Duration: 200}},
		{URL: "https://open.spotify.com/track/" + testSpotifyTrackID, Song: &spotifyTrack{Name: "Unrelated", Artist: "Else", Duration: 200}},
		{URL: "https://youtu.be/direct"},
	}
	failures := runDownloadTasks(executable, []string{"-test.run=^TestSpotifyProcess$", "--"}, tasks, monitor)
	logs := strings.Join(monitor.lines, "\n")
	if failures != 1 || monitor.overall != 1 || !strings.Contains(logs, "downloaded: https://www.youtube.com/watch?v=ccccccccccc") || !strings.Contains(logs, "downloaded: https://youtu.be/direct") {
		t.Fatalf("search/download integration failed: %d, %s", failures, logs)
	}
	if !strings.HasSuffix(monitor.lines[len(monitor.lines)-1], "\nhttps://open.spotify.com/track/"+testSpotifyTrackID) {
		t.Fatal("summary must preserve the failed Spotify song URL")
	}
}

// 显式开启时只读取公开元数据和搜索候选，不下载媒体文件。
func TestSpotifyLiveMetadataAndSearch(t *testing.T) {
	if os.Getenv("GYTDLP_SPOTIFY_LIVE") != "1" {
		t.Skip("network smoke test disabled")
	}
	if err := InitI18n(Config{Language: "en"}); err != nil {
		t.Fatal(err)
	}
	resolver := newSpotifyResolver(spotifyCredentials{})
	single, err := resolver.resolve(context.Background(), "https://open.spotify.com/track/"+testSpotifyTrackID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("track: %s / %s", single.Tracks[0].Artist, single.Tracks[0].Name)
	playlist, err := resolver.resolve(context.Background(), "https://open.spotify.com/playlist/"+testSpotifyPlaylistID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("playlist: %d tracks, limited=%v", len(playlist.Tracks), playlist.MayBeTruncated)
	executable, _ := filepath.Abs("yt-dlp.exe")
	match, title, err := searchSpotifyTrack(executable, nil, single.Tracks[0])
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("YouTube match: %s / %s", title, match)
}
