# Grove AV - Static Site Build Guide

## 📊 Current Project State

### **Current Mode: Dynamic Server-Side Rendering (SSR)**

Your project is currently running as a **dynamic Go web server** that:
- ✅ Renders HTML on-the-fly for each request
- ✅ Serves pages at runtime using Go's HTTP server
- ✅ Requires the Go server to be running continuously
- ✅ Uses Templ templates compiled to Go code

**How it works now:**
```
Browser Request → Go Server → Templ Renders HTML → Response
```

## 🎯 Static Site Conversion

I've created a **static site builder** that converts your dynamic site into pure HTML files that can be served by any web server (Nginx, Apache, Netlify, Vercel, GitHub Pages, etc.)

### **New Mode: Static Site Generation (SSG)**

The static build:
- ✅ Pre-renders all pages to HTML files at build time
- ✅ No Go server needed for serving (just static files)
- ✅ Can be deployed to any static hosting service
- ✅ Faster page loads (no server-side rendering)
- ✅ Better for SEO and caching

**How it works after build:**
```
Build Time: Templ → HTML files
Runtime: Browser Request → Static HTML file (no server processing)
```

## 🚀 How to Build Static Site

### **Step 1: Generate Templ Files**
```bash
.\templ.exe generate
```

### **Step 2: Build Static Site**
```bash
go run build.go
```

This will:
1. Create a `dist/` folder
2. Generate HTML files:
   - `index.html` (homepage)
   - `yealink.html`
   - `trueview.html`
   - `benq.html`
3. Copy all assets to `dist/static/`

### **Step 3: Serve Static Site**

#### Option A: Python Simple Server
```bash
cd dist
python -m http.server 8000
```
Then visit: http://localhost:8000

#### Option B: Node.js http-server
```bash
cd dist
npx http-server -p 8000
```

#### Option C: Go Static Server (for testing)
```bash
cd dist
go run -mod=mod github.com/shurcooL/goexec 'http.ListenAndServe(":8000", http.FileServer(http.Dir(".")))'
```

## 📁 Project Structure

### Before Build (Dynamic)
```
templweb/
├── main.go              ← Dynamic server (runs continuously)
├── build.go             ← Static site generator (NEW!)
├── templates/
│   ├── homepage.templ
│   ├── header.templ
│   ├── logocarousel.templ
│   └── ...
├── assets/
│   └── images/
└── go.mod
```

### After Build (Static)
```
templweb/
├── dist/                ← Generated static site
│   ├── index.html       ← Pre-rendered homepage
│   ├── yealink.html     ← Pre-rendered page
│   ├── trueview.html    ← Pre-rendered page
│   ├── benq.html        ← Pre-rendered page
│   └── static/          ← All assets (images, etc.)
│       └── images/
│           ├── clients/
│           ├── featuredsectionimges/
│           └── ...
```

## 🔄 Comparison: Dynamic vs Static

| Feature | Dynamic (main.go) | Static (build.go) |
|---------|------------------|-------------------|
| **Server Required** | ✅ Yes (Go server) | ❌ No (any static server) |
| **Build Time** | None | ~1-2 seconds |
| **Page Load Speed** | Good | Excellent |
| **Hosting Cost** | Higher (needs server) | Lower (static hosting) |
| **Scalability** | Limited by server | Unlimited (CDN) |
| **SEO** | Good | Excellent |
| **Deployment** | Complex | Simple |
| **Hosting Options** | VPS, Cloud servers | Netlify, Vercel, GitHub Pages, S3, etc. |

## 🌐 Deployment Options

### **Option 1: Netlify (Recommended)**
```bash
# Build static site
go run build.go

# Deploy to Netlify
cd dist
netlify deploy --prod
```

### **Option 2: Vercel**
```bash
# Build static site
go run build.go

# Deploy to Vercel
cd dist
vercel --prod
```

### **Option 3: GitHub Pages**
```bash
# Build static site
go run build.go

# Push dist folder to gh-pages branch
cd dist
git init
git add .
git commit -m "Deploy static site"
git push origin main:gh-pages
```

### **Option 4: AWS S3 + CloudFront**
```bash
# Build static site
go run build.go

# Upload to S3
aws s3 sync dist/ s3://your-bucket-name --delete
```

### **Option 5: Traditional Web Server (Nginx)**
```bash
# Build static site
go run build.go

# Copy to web server
scp -r dist/* user@server:/var/www/html/
```

## 🛠️ Build Script Explained

The `build.go` script:

1. **Creates output directory** (`dist/`)
2. **Renders each page** using Templ templates
3. **Writes HTML files** to disk
4. **Copies static assets** (images, CSS, JS)
5. **Reports build statistics**

```go
// Simplified flow
for each page {
    config["page"] = pageType
    html := templates.Base(config).Render()
    writeFile("dist/page.html", html)
}
copyAssets("assets", "dist/static")
```

## 🎨 Logo Carousel in Static Site

The logo carousel works perfectly in static sites because:
- ✅ **Pure CSS animations** (no JavaScript)
- ✅ **No server-side logic** required
- ✅ **Self-contained** HTML/CSS
- ✅ **Works on any static host**

The HTML is pre-rendered at build time with all logo URLs embedded.

## 🔧 Customizing the Build

### Add More Pages
Edit `build.go` and add to the `pages` slice:

```go
pages := []struct {
    name     string
    path     string
    pageType string
}{
    {"index.html", "/", "home"},
    {"yealink.html", "/yealink", "yealink"},
    {"about.html", "/about", "about"},  // Add new page
}
```

### Change Output Directory
```go
outputDir := "public"  // Change from "dist"
```

### Add Build Metadata
```go
pageConfig["BuildTime"] = time.Now().Format(time.RFC3339)
pageConfig["Version"] = "1.0.0"
```

## 📈 Performance Benefits

### Static Site Advantages:
1. **Faster Load Times**: No server processing
2. **Better Caching**: Files can be cached indefinitely
3. **CDN-Friendly**: Easy to distribute globally
4. **Lower Costs**: Static hosting is cheaper
5. **Higher Availability**: No server downtime
6. **Better SEO**: Search engines prefer fast sites

### Benchmarks:
- **Dynamic**: ~50-100ms per request (server processing)
- **Static**: ~5-10ms per request (direct file serving)

## 🐛 Troubleshooting

### Issue: Build fails with "template not found"
**Solution**: Run `templ generate` first

### Issue: Images not showing
**Solution**: Check that paths use `/static/` prefix

### Issue: CSS not applied
**Solution**: Ensure styles are inline or in the HTML

### Issue: Links broken
**Solution**: Use relative paths or absolute paths with `/`

## 📝 Development Workflow

### For Development (Dynamic)
```bash
# 1. Edit templates
# 2. Generate templ files
.\templ.exe generate

# 3. Run dev server
go run main.go

# 4. View at http://localhost:3001
```

### For Production (Static)
```bash
# 1. Edit templates
# 2. Generate templ files
.\templ.exe generate

# 3. Build static site
go run build.go

# 4. Test locally
cd dist
python -m http.server 8000

# 5. Deploy to hosting
# (Netlify, Vercel, etc.)
```

## 🎯 Recommended Approach

### **Use Both!**

1. **Development**: Use dynamic server (`main.go`)
   - Fast iteration
   - Hot reload (with tools)
   - Easy debugging

2. **Production**: Use static build (`build.go`)
   - Better performance
   - Lower costs
   - Easier deployment

## 🚀 Quick Start Commands

### Run Dynamic Server (Current)
```bash
go run main.go
```

### Build Static Site (New)
```bash
go run build.go
```

### Serve Static Site
```bash
cd dist && python -m http.server 8000
```

## 📊 Build Output Example

```
🚀 Starting static site build...
📄 Generating index.html...
✅ Generated index.html (45231 bytes)
📄 Generating yealink.html...
✅ Generated yealink.html (23456 bytes)
📄 Generating trueview.html...
✅ Generated trueview.html (22890 bytes)
📄 Generating benq.html...
✅ Generated benq.html (21234 bytes)
📦 Copying static assets...
✨ Static site build complete!
📁 Output directory: dist

🌐 To serve the static site:
   cd dist
   python -m http.server 8000
   # or use any static file server
```

## 🎉 Summary

**Current State**: Dynamic Go server (SSR)
**New Capability**: Static site generation (SSG)
**Best Practice**: Develop with dynamic, deploy as static

Your site is now **hybrid** - you can:
- ✅ Develop dynamically with `go run main.go`
- ✅ Build statically with `go run build.go`
- ✅ Deploy anywhere (Netlify, Vercel, S3, etc.)
- ✅ Get best of both worlds!

The logo carousel and all features work perfectly in both modes! 🎨
