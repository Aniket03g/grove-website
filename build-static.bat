@echo off
echo ========================================
echo Grove AV - Static Site Builder
echo ========================================
echo.

echo [1/3] Generating Templ files...
.\templ.exe generate
if %errorlevel% neq 0 (
    echo ERROR: Templ generation failed
    exit /b 1
)
echo Done!
echo.

echo [2/3] Building static site...
go build -o build-static.exe build.go
if %errorlevel% neq 0 (
    echo ERROR: Build compilation failed
    exit /b 1
)
echo Done!
echo.

echo [3/3] Generating static HTML files...
build-static.exe
if %errorlevel% neq 0 (
    echo ERROR: Static generation failed
    exit /b 1
)
echo.

echo ========================================
echo Build Complete!
echo ========================================
echo.
echo Output directory: dist\
echo.
echo To serve the static site:
echo   cd dist
echo   python -m http.server 8000
echo.
echo Then visit: http://localhost:8000
echo.

pause
