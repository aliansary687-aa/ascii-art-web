# Ascii Art Web

A web front end for ASCII art: type some text, pick a banner, and get block letters back in the browser. Go standard library only, with a dark single-page UI and a Docker image.

Built by Ali Ansary, Fady Wadee and Elamir Galal together as the 01Coding ascii-art-web, stylize and dockerize project. The original repository and its commit history sit under Elamir Galal's account on the 01Coding Gitea server, and the Dockerfile carries a `LABEL author="Fady"` from that repo.

![Demo: typing Hello, choosing Shadow, and generating ASCII art](docs/demo.gif)

[Watch the MP4](docs/demo.mp4).

## What it does

- Serves a single page with a text box, a banner picker (`Standard`, `Thinkertoy`, `Shadow`) and a Generate button.
- Renders the submitted text as ASCII art with the chosen banner and shows it in a `<pre>` block under the form.
- Keeps the submitted text and the chosen banner in the form after a submission, so the user can tweak and resubmit.
- Reports errors in the page: an empty input, an unsupported character, or an unknown banner.
- Serves the stylesheet and the background image from `/static/`.

## Run it

```bash
go run .
```

Then open http://localhost:8080. The port is fixed at 8080 in `main.go`.

## Endpoints

| Method | Path | What it does | Status codes |
| :--- | :--- | :--- | :--- |
| `GET` | `/` | The form page | 200, 405 for other methods, 404 for any other path |
| `POST` | `/ascii-art` | Form submission: `inputString` and `banner` | 200 with the art, 400 for empty or unsupported input, 404 for an unknown banner, 405 for other methods |
| `GET` | `/static/` | Stylesheet and images | 200, 404 for a missing file |

The banner is matched case-insensitively, so `Standard`, `standard` and `STANDARD` all work.

## Input rules

- Printable ASCII only (32 to 126). Anything else, including emoji and non-Latin scripts, is rejected with `input contains unsupported character: "…"`.
- A literal `\n` in the text becomes a line break, and real line breaks work too.
- An empty submission is rejected with `Input text cannot be empty.`

## The page

One HTML file, one stylesheet, no JavaScript. The styling is a dark theme built on CSS custom properties in `:root` (background, card, border, text and error colours), a fixed background image at `static/images/1.png`, a card for the form, a monospace `<pre>` block for the result so the art keeps its spacing, a red error box, and a responsive breakpoint for narrow screens. Submitting keeps the current banner selected through `{{ if eq .Banner "..." }}selected{{ end }}`.

## Docker

```bash
docker build -t ascii-art-web .
docker run -p 8080:8080 ascii-art-web
```

The Dockerfile is a two-stage build. The builder is `golang:1.27-alpine`, and it compiles the server with `CGO_ENABLED=0` so the result is a static binary. The final image is `scratch`, so it contains nothing but the binary and the files the server reads at startup: `templates/`, `banners/` and `static/`. It exposes 8080 and runs `./server`. Because the runtime image has no shell and no package manager, the only thing available for debugging is the process output.

## How it works

`main.go` loads the three banners once at startup, parses the template once, registers the routes on a `http.ServeMux`, serves `/static/` from disk and listens on 8080.

`internal/ascii` owns the text side. `InitBanners` reads `banners/{standard,shadow,thinkertoy}.txt` into a map, normalising Windows line endings; `GenerateAscii` looks the banner up (returning `ErrBannerNotFound` when it is missing), validates the input, and `getAscii` assembles the art: each character owns nine lines in a banner file, so its eight glyph rows start at `(char-32)*9 + 1`, and the same row of every character is written side by side into a `strings.Builder`.

`internal/handlers` owns the HTTP side. `InitTemplates` parses the template once; `render` executes it into a `bytes.Buffer` and only then writes the status and the body, so a template failure cannot leave a half-written page; `HomeHandler` and `AsciiHandler` do the method checks and map the three error kinds to 400, 404 and 405 using `errors.Is` against `ascii.ErrBannerNotFound`.

## Project structure

```text
ascii-art-web/
├── main.go                      # banners, templates, routes, static files, listener
├── internal/
│   ├── ascii/
│   │   └── ascii.go             # banner cache, validation, rendering
│   └── handlers/
│       └── handlers.go          # page data, template rendering, HTTP handlers
├── banners/                     # standard.txt, shadow.txt, thinkertoy.txt
├── templates/index.html         # the single page
├── static/css/style.css         # dark theme
├── static/images/1.png          # background image
├── Dockerfile                   # two-stage build, scratch runtime
├── .dockerignore
├── go.mod
└── README.md
```

## Tests

There are no automated tests in this repository. The behaviour documented above was checked by running the server and calling each endpoint.
