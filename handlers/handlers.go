package handlers

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// Parse template once at startup (safe version)
var tmpl *template.Template

func init() {
	var err error
	tmpl, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Println("Template not found:", err)
		tmpl = nil // mark as nil to handle in handlers
	}
}

// GET /
func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "Page not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if tmpl == nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	// Render template with nil data (no ASCII art yet)
	err := tmpl.Execute(w, nil)
	if err != nil {
		log.Println("Error rendering template:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// POST /asciiart
func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if tmpl == nil {
		http.Error(w, "Template not found", http.StatusNotFound)
		return
	}

	// Parse form
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad request: failed to parse form", http.StatusBadRequest)
		return
	}

	input := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate input
	if input == "" {
		http.Error(w, "Bad request: text input cannot be empty", http.StatusBadRequest)
		return
	}
	if banner == "" {
		banner = "standard" // default banner
	}

	// Ensure banner file exists
	bannerPath := filepath.Join("banners", banner+".txt")
	if _, err := os.Stat(bannerPath); os.IsNotExist(err) {
		http.Error(w, "Banner not found", http.StatusNotFound)
		return
	} else if err != nil {
		log.Println("Error checking banner file:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Generate ASCII art
	asciiRes := GetAsciiArt(banner, input)

	// Render template with result
	if err := tmpl.Execute(w, asciiRes); err != nil {
		log.Println("Error rendering template:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}
