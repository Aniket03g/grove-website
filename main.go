package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"templweb/templates"
	"time"

	"github.com/gorilla/handlers"
)

var (
	myMap    map[string]string
	mapMutex sync.RWMutex
)

func main() {
	// Initialize the map with mutex protection
	mapMutex.Lock()
	myMap = make(map[string]string)
	myMap["LogoLight"] = "/images/grove_logo_black.png"
	myMap["LogoDark"] = "/images/grove_logo_white.png"
	myMap["BaseURL"] = "/" // Add base URL for consistent path handling
	mapMutex.Unlock()

	// Create a custom ServeMux
	mux := http.NewServeMux()

	// Redirect handler for /en/product-detail paths
	mux.HandleFunc("/en/product-detail/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/", http.StatusMovedPermanently)
	})

	// Home page route
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		mapMutex.Lock()
		// Set default page to home
		myMap["page"] = "home"

		// Handle different routes
		path := r.URL.Path
		switch {
		case path == "/" || path == "/home":
			myMap["page"] = "home"
		case strings.Contains(path, "/trueview"):
			myMap["page"] = "trueview"
		case strings.Contains(path, "/yealink"):
			myMap["page"] = "yealink"
		case strings.Contains(path, "/benq"):
			myMap["page"] = "benq"
		}

		// Create a copy of the map for this request
		mapCopy := make(map[string]string)
		for k, v := range myMap {
			mapCopy[k] = v
		}
		mapMutex.Unlock()

		// Render the base template with the copy
		component := templates.Base(mapCopy)
		if err := component.Render(r.Context(), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	// Static files handler
	fs := http.StripPrefix("/static/", http.FileServer(http.Dir("assets")))
	mux.Handle("/static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000")
		fs.ServeHTTP(w, r)
	}))

	// Create server with timeouts
	srv := &http.Server{
		Addr:         "0.0.0.0:3001",
		Handler:      handlers.LoggingHandler(os.Stdout, mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel to listen for errors coming from the listener.
	serverErrors := make(chan error, 1)

	// Start the server
	go func() {
		log.Printf("Server is listening on %s...\n", srv.Addr)
		serverErrors <- srv.ListenAndServe()
	}()

	// Channel to listen for an interrupt or terminate signal from the OS.
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Blocking main and waiting for shutdown.
	select {
	case err := <-serverErrors:
		log.Fatalf("Error starting server: %v", err)

	case sig := <-shutdown:
		log.Printf("Start shutdown... Signal: %v\n", sig)

		// Give outstanding requests a timeout for completion.
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		// Asking listener to shut down and shed load.
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("Graceful shutdown did not complete in %v : %v", 15*time.Second, err)
			if err := srv.Close(); err != nil {
				log.Fatalf("Could not stop server gracefully : %v", err)
			}
		}
	}
}
