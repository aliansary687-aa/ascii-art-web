package main

import (
	"ascii-art-web-stylize/internal/ascii"
	"ascii-art-web-stylize/internal/handlers"
	"log"
	"net/http"
)

func main() {
	err := ascii.InitBanners("banners")
	if err != nil {
		log.Fatalf("Fatal: unable to load banners: %v", err)
	}
	err = handlers.InitTemplates("templates/index.html")
	if err != nil {
		log.Fatalf("Fatal: unable to parse templates: %v", err)
	}
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static"))
	mux.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/ascii-art", handlers.AsciiHandler)

	log.Println("Server is running on http://localhost:8080")
	err = http.ListenAndServe(":8080", mux)
	if err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
