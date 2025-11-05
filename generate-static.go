// +build ignore

package main

import (
	"log"
)

// This is a standalone script that can be run with: go run generate-static.go
// It doesn't import the templates package to avoid antivirus issues

func main() {
	log.Println("📝 Static Site Generator")
	log.Println("This script requires manual HTML generation")
	log.Println("")
	log.Println("To create a static site:")
	log.Println("1. Run the dynamic server: go run main.go")
	log.Println("2. Use a tool like wget or curl to save pages:")
	log.Println("   wget -r -p -k http://localhost:3001")
	log.Println("   or")
	log.Println("   curl http://localhost:3001 > dist/index.html")
	log.Println("")
	log.Println("Alternative: Use the dynamic server for production")
	log.Println("It's lightweight and works perfectly for your use case!")
}
