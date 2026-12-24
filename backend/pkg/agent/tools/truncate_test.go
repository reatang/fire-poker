package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTruncateText(t *testing.T) {
	cases := []struct {
		name, in, want string
	}{
		{"empty", "", ""},
		{"short ascii", "abc", "abc"},
		{"ascii at limit", "abcde", "abcde"},
		{"long ascii", "abcdef", "abcde..."},
		{"chinese at limit", "中文注释字", "中文注释字"},
		{"long chinese", "中文注释字符", "中文注释字..."},
		{"mixed", "# 中文😀注释", "# 中文😀..."},
		{"long invalid bytes", "abcd\xe4\xb8", "abcd\uFFFD..."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := truncateText(c.in, 5); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestCodeExecMeta_PreviewTruncatesOnCharacterBoundary(t *testing.T) {
	code := "# " + strings.Repeat("中文注释", 30)
	args, err := json.Marshal(codeExecInput{Language: "python", Code: code})
	if err != nil {
		t.Fatal(err)
	}
	want := "Execute python code:\n" + string([]rune(code)[:100]) + "..."
	if got := CodeExecMeta().FormatPurpose(args); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWebFetch_TruncatesChineseOnCharacterBoundary(t *testing.T) {
	// The leading ASCII letter keeps the byte limits off a character boundary.
	text := "a" + strings.Repeat("中", maxMarkdownLength+10)
	page := "<html><body><p>" + text + "</p></body></html>"
	wantLong := string([]rune(text)[:maxMarkdownLength]) + "..."
	wantText := string([]rune(text)[:maxTextLength]) + "..."

	if got := toMarkdown(page); got != wantLong {
		t.Errorf("toMarkdown: unexpected truncation, got %d bytes, want %d", len(got), len(wantLong))
	}
	if got := extractMainText(page); got != wantText {
		t.Errorf("extractMainText: unexpected truncation, got %d bytes, want %d", len(got), len(wantText))
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte(text))
	}))
	defer srv.Close()
	out, err := webFetchFunc(context.Background(), webFetchInput{URL: srv.URL})
	if err != nil || out.Error != "" {
		t.Fatalf("webFetchFunc: err=%v, out.Error=%q", err, out.Error)
	}
	if out.Content != wantLong {
		t.Errorf("webFetchFunc: unexpected truncation, got %d bytes, want %d", len(out.Content), len(wantLong))
	}
}
