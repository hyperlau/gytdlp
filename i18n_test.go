package main

import "testing"

// 在没有外部语言目录的工作目录中初始化并切换语言，验证程序只依赖内置资源。
func TestEmbeddedLanguagesWithoutExternalFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, initial := range []string{"zh-CN", "en", "unsupported"} {
		lm, err := InitializeLanguage(Config{Language: initial})
		if err != nil {
			t.Fatalf("initialize %s: %v", initial, err)
		}
		want := initial
		if initial == "unsupported" {
			want = "zh-CN"
		}
		if lm.GetCurrentLanguage() != want {
			t.Fatalf("initial language = %s, want %s", lm.GetCurrentLanguage(), want)
		}
		for _, tc := range []struct{ lang, title string }{
			{"zh-CN", "yt-dlp GUI 前端"},
			{"en", "yt-dlp GUI Frontend"},
			{"zh-CN", "yt-dlp GUI 前端"},
		} {
			if err := lm.SetLanguage(tc.lang); err != nil {
				t.Fatal(err)
			}
			if got := lm.Get("app.title"); got != tc.title {
				t.Fatalf("%s title = %q, want %q", tc.lang, got, tc.title)
			}
		}
	}
}
