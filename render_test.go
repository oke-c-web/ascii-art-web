package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func loadStandard(t *testing.T) map[rune][]string {
	t.Helper()
	banner, err := LoadBanner("banners/standard.txt")
	if err != nil {
		t.Fatalf("LoadBanner: %v", err)
	}
	return banner
}

func TestLoadBannerCoversPrintableASCII(t *testing.T) {
	banner := loadStandard(t)

	if len(banner) != lastChar-firstChar+1 {
		t.Fatalf("got %d characters, want %d", len(banner), lastChar-firstChar+1)
	}
	for ch := rune(firstChar); ch <= lastChar; ch++ {
		rows, ok := banner[ch]
		if !ok {
			t.Fatalf("character %q is missing", ch)
		}
		if len(rows) != charHeight {
			t.Fatalf("character %q has %d rows, want %d", ch, len(rows), charHeight)
		}
	}
}

func TestLoadBannersFindsEveryFile(t *testing.T) {
	set, err := LoadBanners("banners")
	if err != nil {
		t.Fatalf("LoadBanners: %v", err)
	}
	for _, want := range []string{"standard", "shadow", "thinkertoy"} {
		if _, ok := set[want]; !ok {
			t.Errorf("banner %q was not loaded", want)
		}
	}
	if got := len(set.Names()); got != 3 {
		t.Errorf("got %d banners, want 3", got)
	}
}

func TestGenerateArtRowCount(t *testing.T) {
	banner := loadStandard(t)

	cases := []struct {
		name     string
		input    string
		wantRows int
	}{
		{"single line", "A", charHeight},
		{"two lines", "A\nB", charHeight * 2},
		{"blank line between", "A\n\nB", charHeight*2 + 1},
		{"single space", " ", charHeight},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			art, err := GenerateArt(tc.input, banner)
			if err != nil {
				t.Fatalf("GenerateArt: %v", err)
			}
			got := strings.Count(art, "\n")
			if got != tc.wantRows {
				t.Fatalf("got %d rows, want %d\nart:\n%s", got, tc.wantRows, art)
			}
		})
	}
}

func TestGenerateArtKnownGlyph(t *testing.T) {
	banner := loadStandard(t)

	art, err := GenerateArt("A", banner)
	if err != nil {
		t.Fatalf("GenerateArt: %v", err)
	}

	want := strings.Join(banner['A'], "\n") + "\n"
	if art != want {
		t.Fatalf("art does not match the banner rows for A\n got:\n%q\nwant:\n%q", art, want)
	}
	if !strings.Contains(art, "_") || !strings.Contains(art, "/") {
		t.Fatalf("expected A to contain the usual _ and / strokes, got:\n%s", art)
	}
}

func TestGenerateArtRejectsNonASCII(t *testing.T) {
	banner := loadStandard(t)

	if _, err := GenerateArt("café", banner); err == nil {
		t.Fatal("expected an error for a non-ASCII character, got nil")
	}
	if _, err := GenerateArt("tab\there", banner); err == nil {
		t.Fatal("expected an error for a tab character, got nil")
	}
}

func TestGenerateArtKeepsColumnsAligned(t *testing.T) {
	banner := loadStandard(t)

	art, err := GenerateArt("Hi", banner)
	if err != nil {
		t.Fatalf("GenerateArt: %v", err)
	}
	rows := strings.Split(strings.TrimSuffix(art, "\n"), "\n")
	if len(rows) != charHeight {
		t.Fatalf("got %d rows, want %d", len(rows), charHeight)
	}
	wantWidth := len(banner['H'][0]) + len(banner['i'][0])
	for i, row := range rows {
		if len(row) != wantWidth {
			t.Fatalf("row %d is %d characters wide, want %d", i, len(row), wantWidth)
		}
	}
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	set, err := LoadBanners("banners")
	if err != nil {
		t.Fatalf("LoadBanners: %v", err)
	}
	banners = set
	pageTmpl = parsePageTemplate()

	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/ascii", asciiHandler)
	return httptest.NewServer(mux)
}

func TestHandlers(t *testing.T) {
	srv := newTestServer(t)
	defer srv.Close()

	t.Run("GET / serves the form", func(t *testing.T) {
		res, err := http.Get(srv.URL + "/")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("status %d, want 200", res.StatusCode)
		}
	})

	t.Run("unknown path is 404", func(t *testing.T) {
		res, err := http.Get(srv.URL + "/nope")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusNotFound {
			t.Fatalf("status %d, want 404", res.StatusCode)
		}
	})

	t.Run("GET /ascii is 405", func(t *testing.T) {
		res, err := http.Get(srv.URL + "/ascii")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusMethodNotAllowed {
			t.Fatalf("status %d, want 405", res.StatusCode)
		}
	})

	t.Run("POST with empty text is 400", func(t *testing.T) {
		res, err := http.PostForm(srv.URL+"/ascii", url.Values{"text": {""}, "banner": {"standard"}})
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Fatalf("status %d, want 400", res.StatusCode)
		}
	})

	t.Run("POST with unknown banner is 400", func(t *testing.T) {
		res, err := http.PostForm(srv.URL+"/ascii", url.Values{"text": {"hi"}, "banner": {"nope"}})
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Fatalf("status %d, want 400", res.StatusCode)
		}
	})

	t.Run("POST with valid input returns art", func(t *testing.T) {
		res, err := http.PostForm(srv.URL+"/ascii", url.Values{"text": {"Go"}, "banner": {"standard"}})
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("status %d, want 200", res.StatusCode)
		}
	})
}
