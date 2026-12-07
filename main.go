package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strings"
)

// bannerSet holds every banner loaded at start-up, keyed by name
// ("standard", "shadow", "thinkertoy").
type bannerSet map[string]map[rune][]string

// pageData is everything the HTML template needs.
type pageData struct {
	Text        string
	BannerNames []string
	Selected    string
	Art         string
	Error       string
}

var (
	banners  bannerSet
	pageTmpl *template.Template
)

func main() {
	var err error
	banners, err = LoadBanners("banners")
	if err != nil {
		log.Fatalf("could not load banners: %v", err)
	}

	pageTmpl = parsePageTemplate()

	mux := http.NewServeMux()
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/ascii", asciiHandler)

	addr := ":8080"
	log.Printf("ASCII Art Web listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

// homeHandler serves the form. Anything other than "/" is a 404.
func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}
	renderPage(w, pageData{
		BannerNames: banners.Names(),
		Selected:    "standard",
	})
}

// asciiHandler turns the submitted text into ASCII art.
func asciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "405 method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "400 bad request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	name := r.FormValue("banner")
	if name == "" {
		name = "standard"
	}

	if strings.TrimSpace(text) == "" {
		w.WriteHeader(http.StatusBadRequest)
		renderPage(w, pageData{
			BannerNames: banners.Names(),
			Selected:    name,
			Error:       "Type something first.",
		})
		return
	}

	banner, ok := banners[name]
	if !ok {
		w.WriteHeader(http.StatusBadRequest)
		renderPage(w, pageData{
			BannerNames: banners.Names(),
			Selected:    "standard",
			Error:       fmt.Sprintf("There is no banner called %q.", name),
		})
		return
	}

	art, err := GenerateArt(text, banner)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		renderPage(w, pageData{
			BannerNames: banners.Names(),
			Selected:    name,
			Text:        text,
			Error:       err.Error(),
		})
		return
	}

	renderPage(w, pageData{
		BannerNames: banners.Names(),
		Selected:    name,
		Text:        text,
		Art:         art,
	})
}

// parsePageTemplate builds the page template.
func parsePageTemplate() *template.Template {
	return template.Must(template.New("page").Parse(pageHTML))
}

func renderPage(w http.ResponseWriter, data pageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := pageTmpl.Execute(w, data); err != nil {
		log.Printf("template: %v", err)
	}
}

// Names returns the banner names in a stable order.
func (b bannerSet) Names() []string {
	names := make([]string, 0, len(b))
	for name := range b {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

const pageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ASCII Art Web</title>
<style>
  :root { color-scheme: dark; }
  * { box-sizing: border-box; }
  body {
    margin: 0; min-height: 100vh; background: #0d1117; color: #e6edf3;
    font-family: ui-sans-serif, system-ui, -apple-system, "Segoe UI", sans-serif;
    display: flex; justify-content: center; padding: 48px 20px;
  }
  main { width: 100%; max-width: 860px; }
  h1 { font-size: 26px; margin: 0 0 6px; letter-spacing: -0.3px; }
  .lede { color: #8b949e; margin: 0 0 28px; font-size: 15px; }
  form { display: grid; gap: 8px; margin-bottom: 28px; }
  label { font-size: 13px; color: #8b949e; font-weight: 600; }
  textarea, select {
    width: 100%; background: #161b22; color: #e6edf3; border: 1px solid #30363d;
    border-radius: 8px; padding: 12px; font-size: 15px; font-family: inherit;
  }
  textarea { resize: vertical; min-height: 92px; }
  textarea:focus, select:focus { outline: 2px solid #2f81f7; outline-offset: -1px; }
  button {
    justify-self: start; margin-top: 6px; background: #238636; color: #fff;
    border: 0; border-radius: 8px; padding: 11px 22px; font-size: 15px;
    font-weight: 600; cursor: pointer; font-family: inherit;
  }
  button:hover { background: #2ea043; }
  pre {
    background: #161b22; border: 1px solid #30363d; border-radius: 10px;
    padding: 20px; overflow-x: auto; font-size: 12px; line-height: 1.15;
    margin: 0; color: #7ee787;
  }
  .error {
    color: #ff7b72; background: #161b22; border: 1px solid #f85149;
    border-radius: 8px; padding: 12px 14px; margin: 0 0 20px; font-size: 14px;
  }
</style>
</head>
<body>
<main>
  <h1>ASCII Art Web</h1>
  <p class="lede">Type some text, pick a banner, and get it back in ASCII art.</p>

  <form action="/ascii" method="POST">
    <label for="text">Your text</label>
    <textarea id="text" name="text" rows="3" placeholder="Hello" required>{{.Text}}</textarea>

    <label for="banner">Banner</label>
    <select id="banner" name="banner">
      {{range .BannerNames}}<option value="{{.}}"{{if eq . $.Selected}} selected{{end}}>{{.}}</option>
      {{end}}
    </select>

    <button type="submit">Render</button>
  </form>

  {{if .Error}}<p class="error">{{.Error}}</p>{{end}}
  {{if .Art}}<pre>{{.Art}}</pre>{{end}}
</main>
</body>
</html>
`
