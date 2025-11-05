# Logo Carousel Component Documentation

## Overview
The `LogoCarousel` is a reusable Templ component that creates a smooth, infinite horizontal scrolling animation of company logos. It's built with **pure CSS animations** (no JavaScript required), making it perfect for static site deployments.

## Features
- ✅ **Pure CSS Animation** - No JavaScript dependencies
- ✅ **Infinite Smooth Scrolling** - Seamless loop with no gaps
- ✅ **Hover Interaction** - Pauses animation and highlights logos on hover
- ✅ **Fully Responsive** - Adapts to all screen sizes
- ✅ **Static Site Compatible** - Works perfectly with static serving
- ✅ **Grayscale Effect** - Logos are grayscale by default, color on hover
- ✅ **Gradient Fade Edges** - Smooth fade effect on left and right edges
- ✅ **Lazy Loading** - Images use lazy loading for better performance

## File Location
```
templates/
  └── logocarousel.templ
```

## Component Variants

### 1. LogoCarousel (Light Background)
Use this variant on white or light backgrounds.

```go
@LogoCarousel([]string{
    "/static/images/clients/logo1.png",
    "/static/images/clients/logo2.png",
    "/static/images/clients/logo3.png",
})
```

### 2. LogoCarouselDark (Dark Background)
Use this variant on dark backgrounds (e.g., #2c3e50).

```go
@LogoCarouselDark([]string{
    "/static/images/clients/logo1.png",
    "/static/images/clients/logo2.png",
})
```

## Usage Examples

### Example 1: Basic Usage in Homepage
```go
<section style="background: white; padding: 80px 0;">
    <div class="container">
        <h2>Our Partners</h2>
    </div>
    @LogoCarousel([]string{
        "/static/images/clients/AMUL.jpg",
        "/static/images/clients/honda.jpg",
        "/static/images/clients/yazaki.png",
    })
</section>
```

### Example 2: Dark Background Usage
```go
<section style="background: #2c3e50; padding: 80px 0;">
    <div class="container">
        <h2 style="color: white;">Trusted Partners</h2>
    </div>
    @LogoCarouselDark([]string{
        "/static/images/clients/logo1.png",
        "/static/images/clients/logo2.png",
    })
</section>
```

### Example 3: In Any Templ Page
```go
package templates

templ MyPage(m map[string]string) {
    <!DOCTYPE html>
    <html>
    <head>
        <title>My Page</title>
    </head>
    <body>
        <h1>Welcome</h1>
        
        @LogoCarousel([]string{
            "/static/images/clients/client1.png",
            "/static/images/clients/client2.png",
            "/static/images/clients/client3.png",
            "/static/images/clients/client4.png",
        })
        
    </body>
    </html>
}
```

## How It Works

### 1. **Duplication for Seamless Loop**
The component renders the logo array **twice** to create a seamless infinite loop:
```
[Logo1, Logo2, Logo3] + [Logo1, Logo2, Logo3]
```

### 2. **CSS Animation**
The animation uses `translateX` to move the entire track from 0 to -50%:
```css
@keyframes scroll {
    0% { transform: translateX(0); }
    100% { transform: translateX(-50%); }
}
```
Since the logos are duplicated, when it reaches -50%, it appears to loop seamlessly.

### 3. **Hover Pause**
When you hover over the container, the animation pauses:
```css
.logo-carousel-container:hover .logo-carousel-track {
    animation-play-state: paused;
}
```

### 4. **Grayscale to Color Effect**
Logos start grayscale and become colored on hover:
```css
.logo-carousel-item img {
    filter: grayscale(100%) opacity(0.6);
}

.logo-carousel-item:hover img {
    filter: grayscale(0%) opacity(1);
    transform: scale(1.15);
}
```

## Customization Options

### Adjust Animation Speed
In `logocarousel.templ`, find this line:
```css
animation: scroll 40s linear infinite;
```
- **Slower**: Increase `40s` to `60s` or higher
- **Faster**: Decrease `40s` to `20s` or lower

### Change Logo Size
Modify these values:
```css
.logo-carousel-item img {
    max-width: 140px;  /* Change this */
    max-height: 80px;  /* Change this */
}
```

### Adjust Spacing Between Logos
Change the gap value:
```css
.logo-carousel-track {
    gap: 4rem;  /* Change this (2rem, 3rem, 5rem, etc.) */
}
```

### Modify Fade Gradient Width
Adjust the gradient mask width:
```css
.logo-carousel-container::before,
.logo-carousel-container::after {
    width: 150px;  /* Change this */
}
```

### Change Hover Scale Effect
Modify the scale value:
```css
.logo-carousel-item:hover img {
    transform: scale(1.15);  /* Change 1.15 to 1.2, 1.3, etc. */
}
```

## Static Site Compatibility

### Why It Works with Static Sites
1. **No JavaScript Required** - All animation is CSS-based
2. **No Server-Side Logic** - Component only renders HTML/CSS
3. **No Dynamic Data** - Logo URLs are passed as static strings
4. **Self-Contained** - All styles are scoped within the component

### Deployment Process
1. **Generate Templ Files**:
   ```bash
   templ generate
   ```

2. **Build Go Binary**:
   ```bash
   go build -o server main.go
   ```

3. **Run Server**:
   ```bash
   ./server
   ```

4. **Static Export** (if needed):
   The rendered HTML can be saved and served by any static web server (Nginx, Apache, Netlify, Vercel, etc.)

## Browser Compatibility
- ✅ Chrome/Edge (all versions)
- ✅ Firefox (all versions)
- ✅ Safari (all versions)
- ✅ Mobile browsers (iOS Safari, Chrome Mobile)

## Performance Considerations

### Image Optimization
- Use **WebP** format for better compression
- Optimize images to be under 50KB each
- Recommended dimensions: 300x150px or similar aspect ratio

### Lazy Loading
The component uses `loading="lazy"` attribute:
```html
<img src="..." loading="lazy"/>
```

### Best Practices
1. **Limit Logo Count**: Use 8-15 logos for optimal performance
2. **Consistent Sizing**: Keep all logos similar in dimensions
3. **Transparent Backgrounds**: Use PNG or WebP with transparency
4. **Compress Images**: Use tools like TinyPNG or ImageOptim

## Troubleshooting

### Issue: Animation is Jerky
**Solution**: Ensure all images are the same size and properly optimized.

### Issue: Logos Don't Appear
**Solution**: Check that image paths are correct and start with `/static/`

### Issue: No Hover Effect
**Solution**: Make sure you're not overriding the CSS with other styles.

### Issue: Animation Too Fast/Slow
**Solution**: Adjust the animation duration in the CSS (see Customization section).

### Issue: Gaps in the Loop
**Solution**: Ensure you have enough logos (minimum 6-8 recommended) for smooth looping.

## Integration Checklist

- [ ] Create `logocarousel.templ` in `templates/` folder
- [ ] Run `templ generate` to compile the component
- [ ] Add logo images to `assets/images/clients/` folder
- [ ] Import component in your page: `@LogoCarousel([]string{...})`
- [ ] Test the animation in browser
- [ ] Verify hover effects work
- [ ] Check responsive behavior on mobile
- [ ] Optimize logo images for web

## Advanced Usage

### Multiple Carousels on Same Page
You can use multiple carousels with different logo sets:

```go
// Partners Section
@LogoCarousel([]string{
    "/static/images/clients/partner1.png",
    "/static/images/clients/partner2.png",
})

// Clients Section
@LogoCarousel([]string{
    "/static/images/clients/client1.png",
    "/static/images/clients/client2.png",
})
```

### Conditional Rendering
```go
if len(logoUrls) > 0 {
    @LogoCarousel(logoUrls)
} else {
    <p>No partners to display</p>
}
```

## Summary

The Logo Carousel component is a **production-ready**, **zero-JavaScript** solution for displaying company logos with smooth infinite scrolling. It's:

- 🎨 **Beautiful** - Smooth animations with hover effects
- ⚡ **Fast** - Pure CSS, no JavaScript overhead
- 📱 **Responsive** - Works on all devices
- 🔧 **Customizable** - Easy to modify colors, speed, sizing
- 🚀 **Static-Friendly** - Perfect for static site deployments

Perfect for showcasing partners, clients, sponsors, or any logo showcase on your website!
