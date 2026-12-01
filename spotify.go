package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// 凭据只在本次程序会话内保存，不写入配置、命令参数或日志。
type spotifyCredentials struct{ AccessToken string }
type spotifyTrack struct {
	URL, Name, Artist string
	Duration          float64
}
type spotifyCollection struct {
	Tracks         []spotifyTrack
	MayBeTruncated bool
	Skipped        int
}
type spotifyResolver struct {
	client             *http.Client
	credentials        spotifyCredentials
	embedBase, apiBase string
}

func newSpotifyResolver(credentials spotifyCredentials) *spotifyResolver {
	return &spotifyResolver{
		client: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			if via[0].Header.Get("Authorization") != "" && (req.URL.Host != via[0].URL.Host || req.URL.Scheme != via[0].URL.Scheme) {
				return fmt.Errorf("invalid API redirect")
			}
			return nil
		}},
		credentials: credentials, embedBase: "https://open.spotify.com/embed",
		apiBase: "https://api.spotify.com/v1",
	}
}

// 支持分享链接查询参数、国际化路径和嵌入链接；限制域名与 ID，避免误判普通 URL。
func spotifyLink(raw string) (kind, id string, recognized bool, err error) {
	u, e := url.Parse(raw)
	if e != nil || !strings.EqualFold(u.Hostname(), "open.spotify.com") {
		return "", "", false, nil
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) > 0 && (strings.HasPrefix(parts[0], "intl-") || parts[0] == "embed") {
		parts = parts[1:]
	}
	if len(parts) != 2 || (parts[0] != "track" && parts[0] != "playlist") || !spotifyID.MatchString(parts[1]) {
		return "", "", true, fmt.Errorf("%s", T("spotify.unsupported"))
	}
	return parts[0], parts[1], true, nil
}

var spotifyID = regexp.MustCompile(`^[A-Za-z0-9]{22}$`)

func (r *spotifyResolver) resolve(ctx context.Context, raw string) (spotifyCollection, error) {
	kind, id, _, err := spotifyLink(raw)
	if err != nil {
		return spotifyCollection{}, err
	}
	if r.credentials.AccessToken != "" {
		return r.resolveAPI(ctx, kind, id)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.embedBase+"/"+kind+"/"+id, nil)
	if err != nil {
		return spotifyCollection{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")
	data, err := r.request(req)
	if err != nil {
		return spotifyCollection{}, err
	}
	return parseSpotifyEmbed(data, kind, id)
}

// 只提取页面内的结构化歌曲元数据，不下载 Spotify 的音频预览。
func parseSpotifyEmbed(data []byte, kind, id string) (spotifyCollection, error) {
	var state struct {
		Props struct {
			PageProps struct {
				State struct {
					Data struct {
						Entity struct {
							Type, ID, Name, Title, URI string
							Duration                   float64
							Artists                    []struct{ Name string }
							TrackList                  []struct {
								URI, Title, Subtitle, EntityType string
								Duration                         float64
							}
						}
					}
				}
			}
		}
	}
	script := regexp.MustCompile(`(?s)<script\b[^>]*\bid=["']__NEXT_DATA__["'][^>]*>(.*?)</script>`).FindSubmatch(data)
	if len(script) != 2 || json.Unmarshal(script[1], &state) != nil {
		return spotifyCollection{}, fmt.Errorf("%s", T("spotify.unavailable"))
	}
	entity := state.Props.PageProps.State.Data.Entity
	if entity.Type != kind || (entity.ID != id && entity.URI != "spotify:"+kind+":"+id) {
		return spotifyCollection{}, fmt.Errorf("%s", T("spotify.unavailable"))
	}
	result := spotifyCollection{}
	if kind == "track" {
		artists := []string{}
		for _, a := range entity.Artists {
			if a.Name != "" {
				artists = append(artists, a.Name)
			}
		}
		name := entity.Name
		if name == "" {
			name = entity.Title
		}
		if name == "" || len(artists) == 0 {
			return result, fmt.Errorf("%s", T("spotify.unavailable"))
		}
		result.Tracks = append(result.Tracks, spotifyTrack{"https://open.spotify.com/track/" + id, name, strings.Join(artists, ", "), entity.Duration / 1000})
	} else {
		// Spotify 嵌入页通常只返回前 100 首；达到此数量时必须提示可能不完整。
		result.MayBeTruncated = len(entity.TrackList) >= 100
		for _, track := range entity.TrackList {
			trackID := strings.TrimPrefix(track.URI, "spotify:track:")
			if !strings.HasPrefix(track.URI, "spotify:track:") || !spotifyID.MatchString(trackID) || track.Title == "" || track.Subtitle == "" {
				result.Skipped++
				continue
			}
			result.Tracks = append(result.Tracks, spotifyTrack{"https://open.spotify.com/track/" + trackID, track.Title, track.Subtitle, track.Duration / 1000})
		}
	}
	if len(result.Tracks) == 0 {
		return result, fmt.Errorf("%s", T("spotify.unavailable"))
	}
	return result, nil
}

// 错误只输出 HTTP 状态码，不输出请求头或令牌响应。
func (r *spotifyResolver) request(req *http.Request) ([]byte, error) {
	response, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s", T("spotify.network_error"))
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(T("spotify.http_error"), response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 8*1024*1024+1))
	if err != nil || len(data) > 8*1024*1024 {
		return nil, fmt.Errorf("%s", T("spotify.unavailable"))
	}
	return data, nil
}

type spotifyAPITrack struct {
	ID, Name, Type string
	DurationMS     float64 `json:"duration_ms"`
	IsLocal        bool    `json:"is_local"`
	Artists        []struct{ Name string }
}

func (t spotifyAPITrack) song() (spotifyTrack, bool) {
	artists := []string{}
	for _, a := range t.Artists {
		if a.Name != "" {
			artists = append(artists, a.Name)
		}
	}
	if t.IsLocal || (t.Type != "" && t.Type != "track") || !spotifyID.MatchString(t.ID) || t.Name == "" || len(artists) == 0 {
		return spotifyTrack{}, false
	}
	return spotifyTrack{"https://open.spotify.com/track/" + t.ID, t.Name, strings.Join(artists, ", "), t.DurationMS / 1000}, true
}

func (r *spotifyResolver) apiGet(ctx context.Context, endpoint string) ([]byte, error) {
	// 分页 URL 必须仍属于同一个 API，绝不把 Bearer token 发到外部地址。
	base, _ := url.Parse(r.apiBase)
	next, err := url.Parse(endpoint)
	if err != nil || next.Scheme != base.Scheme || next.Host != base.Host || !strings.HasPrefix(next.Path, base.Path+"/") {
		return nil, fmt.Errorf("%s", T("spotify.api_error"))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+r.credentials.AccessToken)
	return r.request(req)
}

func (r *spotifyResolver) resolveAPI(ctx context.Context, kind, id string) (spotifyCollection, error) {
	result := spotifyCollection{}
	if kind == "track" {
		data, err := r.apiGet(ctx, r.apiBase+"/tracks/"+id)
		if err != nil {
			return result, err
		}
		var track spotifyAPITrack
		if json.Unmarshal(data, &track) != nil {
			return result, fmt.Errorf("%s", T("spotify.api_error"))
		}
		song, ok := track.song()
		if !ok {
			return result, fmt.Errorf("%s", T("spotify.unavailable"))
		}
		result.Tracks = append(result.Tracks, song)
		return result, nil
	}
	// 新 API 使用 /items；歌曲对象兼容 item 和旧版 track 字段。
	next := r.apiBase + "/playlists/" + id + "/items?limit=50"
	visited := map[string]bool{}
	for next != "" {
		if visited[next] || len(visited) >= 1000 {
			return spotifyCollection{}, fmt.Errorf("%s", T("spotify.api_error"))
		}
		visited[next] = true
		data, err := r.apiGet(ctx, next)
		if err != nil {
			return spotifyCollection{}, err
		}
		var page struct {
			Next  string
			Items []struct {
				Track *spotifyAPITrack
				Item  *spotifyAPITrack
			}
		}
		if json.Unmarshal(data, &page) != nil || page.Items == nil {
			return spotifyCollection{}, fmt.Errorf("%s", T("spotify.api_error"))
		}
		for _, entry := range page.Items {
			track := entry.Item
			if track == nil {
				track = entry.Track
			}
			if track == nil {
				result.Skipped++
				continue
			}
			song, ok := track.song()
			if !ok {
				result.Skipped++
				continue
			}
			result.Tracks = append(result.Tracks, song)
		}
		next = page.Next
	}
	if len(result.Tracks) == 0 {
		return result, fmt.Errorf("%s", T("spotify.unavailable"))
	}
	return result, nil
}
