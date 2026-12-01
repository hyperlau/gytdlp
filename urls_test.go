package main

import (
	"reflect"
	"testing"
)

func TestParseDownloadURLs(t *testing.T) {
	a := "https://www.youtube.com/watch?v=a&x=1"
	b := "https://youtu.be/b"
	for _, input := range []string{"  " + a + "\r\n\r\n" + b + "  ", a + "\n\n" + b, a + "\r" + b} {
		got, line, err := parseDownloadURLs(input)
		if err != nil || line != 0 || !reflect.DeepEqual(got, []string{a, b}) {
			t.Fatalf("parse %q = %v, %d, %v", input, got, line, err)
		}
	}
	urls, _, err := parseDownloadURLs(" \r\n\t\n")
	if err != nil || len(urls) != 0 {
		t.Fatal("blank lines must not become downloads")
	}
	for _, invalid := range []string{"--verbose", "file:///tmp/video", "https://", "https://youtu.be/a https://youtu.be/b"} {
		_, line, err := parseDownloadURLs(a + "\n\n" + invalid)
		if err == nil || line != 3 {
			t.Fatalf("expected invalid line 3 for %q: %d, %v", invalid, line, err)
		}
	}
}

func TestBatchArgumentsAndPlaylists(t *testing.T) {
	urls := []string{"https://youtu.be/a", "https://www.youtube.com/playlist?list=b"}
	if !containsPlaylistURL(urls) || containsPlaylistURL(urls[:1]) {
		t.Fatal("mixed playlist detection failed")
	}
	got := appendDownloadURLs([]string{"-f", "bestaudio"}, urls)
	want := []string{"-f", "bestaudio", "--no-abort-on-error", "--", urls[0], urls[1]}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("arguments = %v, want %v", got, want)
	}
	if got := appendDownloadURLs(nil, urls[:1]); !reflect.DeepEqual(got, []string{"--", urls[0]}) {
		t.Fatalf("single URL arguments = %v", got)
	}
}
