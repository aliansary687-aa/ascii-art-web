package handlers

import (
	"ascii-art-web-stylize/internal/ascii"
	"bytes"
	"errors"
	"html/template"
	"net/http"
)

// Page Data This struct hold the data that will be passed to the template file.
type PageData struct {
	AsciiResult  string
	ErrorMessage string
	InputString  string
	Banner       string
}

var tmpl *template.Template

// InitTemplates parses templates once at application startup
func InitTemplates(pattern string) error {
	var err error
	tmpl, err = template.ParseFiles(pattern)
	if err != nil {
		return err
	}
	return nil
}

func render(w http.ResponseWriter, status int, data PageData) {
	var buf bytes.Buffer
	err := tmpl.Execute(&buf, data)
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	buf.WriteTo(w)
}

// HomeHandler serves the landing page.
// It takes http.ResponseWriter and a http.Request
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	render(w, http.StatusOK, PageData{})
}

// AsciiHandler Handle the Generation Request.
// It takes http.ResponseWriter and a http.Request,
func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "405 Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	input := r.FormValue("inputString")
	banner := r.FormValue("banner")
	if len(input) == 0 {
		render(w, http.StatusBadRequest, PageData{
			ErrorMessage: "Input text cannot be empty.",
			InputString:  input,
			Banner:       banner,
		})
		return
	}
	result, err := ascii.GenerateAscii(banner, input)
	if err != nil {
		// Differentiate 404 (missing banner) from 400 (invalid characters)
		if errors.Is(err, ascii.ErrBannerNotFound) {
			render(w, http.StatusNotFound, PageData{
				ErrorMessage: err.Error(),
				InputString:  input,
				Banner:       banner,
			})
			return
		}
		render(w, http.StatusBadRequest, PageData{
			ErrorMessage: err.Error(),
			InputString:  input,
			Banner:       banner,
		})
		return
	}

	render(w, http.StatusOK, PageData{
		AsciiResult: result,
		InputString: input,
		Banner:      banner,
	})
}
