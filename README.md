# ascii-art-web

A Go web server that turns your text into ASCII art in the browser.

Type a word, pick a banner, hit Render, and the page gives you the text drawn in
characters.

## What it does

- Serves a form at `/` with a text box and a banner selector
- `POST /ascii` renders the submitted text in the chosen banner
- Ships three banners: `standard`, `shadow` and `thinkertoy`, each covering all 95
  printable ASCII characters
- Handles multi-line input, and keeps blank lines blank in the output
- Answers with the right status code: `400` for empty text or a character the banner
  cannot draw, `404` for an unknown path, `405` for the wrong method

## Run it

```bash
go run .
```

Then open <http://localhost:8080>.

No dependencies to install and no build step: the banner files are read from
`banners/` at start-up.

## Test it

```bash
go test ./...
```

The suite covers banner parsing, row counts per input line, column alignment across
characters, rejection of non-ASCII input, and every HTTP status code the handlers
return.

## Endpoints

| Method | Path | Behaviour |
| --- | --- | --- |
| `GET` | `/` | The form |
| `POST` | `/ascii` | Renders the `text` field using the `banner` field |
| anything else | any path | `404` |

## How the rendering works

Each banner file is 855 lines: 95 characters, 9 lines each. Every block is one blank
separator line followed by 8 rows of art, in ASCII order starting at the space
character (32).

`GenerateArt` walks the input line by line. For each line it prints the same row index
from every character's block, which is what keeps the columns aligned. A blank input
line becomes a single blank output line.

## Project layout

```
ascii-art-web/
├── main.go             server, routes, HTML handlers, page template
├── render.go           banner loading and the art generator
├── render_test.go      unit and HTTP tests
├── go.mod
└── banners/
    ├── standard.txt
    ├── shadow.txt
    └── thinkertoy.txt
```

## Built with

Go, standard library only: `net/http`, `html/template`, `os`, `strings`, `sort`.
