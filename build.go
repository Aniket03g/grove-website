package main

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"templweb/templates"
)

// Static site builder - generates HTML files from Templ templates
func main() {
	log.Println("🚀 Starting static site build...")

	// Create output directory
	outputDir := "dist"
	if err := os.RemoveAll(outputDir); err != nil {
		log.Fatalf("Failed to clean output directory: %v", err)
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("Failed to create output directory: %v", err)
	}

	// Initialize the map with configuration
	pageConfig := make(map[string]string)
	pageConfig["LogoLight"] = "/static/images/grove_logo_black.png"
	pageConfig["LogoDark"] = "/static/images/grove_logo_white.png"
	pageConfig["BaseURL"] = "/"

	// Define pages to generate
	pages := []struct {
		name     string
		path     string
		pageType string
	}{
		{"index.html", "/", "home"},
		{"yealink.html", "/yealink", "yealink"},
		{"trueview.html", "/trueview", "trueview"},
		{"benq.html", "/benq", "benq"},
	}

	// Generate each page
	for _, page := range pages {
		log.Printf("📄 Generating %s...", page.name)
		
		// Set page type
		pageConfig["page"] = page.pageType

		// Render template to buffer
		var buf bytes.Buffer
		component := templates.Base(pageConfig)
		if err := component.Render(context.Background(), &buf); err != nil {
			log.Fatalf("Failed to render %s: %v", page.name, err)
		}

		// Write to file
		outputPath := filepath.Join(outputDir, page.name)
		if err := os.WriteFile(outputPath, buf.Bytes(), 0644); err != nil {
			log.Fatalf("Failed to write %s: %v", page.name, err)
		}

		log.Printf("✅ Generated %s (%d bytes)", page.name, buf.Len())
	}

	// Copy static assets
	log.Println("📦 Copying static assets...")
	if err := copyDir("assets", filepath.Join(outputDir, "static")); err != nil {
		log.Fatalf("Failed to copy assets: %v", err)
	}

	log.Println("✨ Static site build complete!")
	log.Printf("📁 Output directory: %s", outputDir)
	log.Println("\n🌐 To serve the static site:")
	log.Println("   cd dist")
	log.Println("   python -m http.server 8000")
	log.Println("   # or use any static file server")
}

// copyDir recursively copies a directory
func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Get relative path
		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		// Create destination path
		dstPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			// Create directory
			return os.MkdirAll(dstPath, info.Mode())
		}

		// Copy file
		return copyFile(path, dstPath)
	})
}

// copyFile copies a single file
func copyFile(src, dst string) error {
	// Create destination directory if it doesn't exist
	dstDir := filepath.Dir(dst)
	if err := os.MkdirAll(dstDir, 0755); err != nil {
		return err
	}

	// Open source file
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	// Create destination file
	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	// Copy contents
	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return err
	}

	// Copy permissions
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.Chmod(dst, srcInfo.Mode())
}
