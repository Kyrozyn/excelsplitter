@echo off
echo =======================================================
echo   Building Excel Splitter (Optimized & Console-Free)   
echo =======================================================
echo.

echo [1/2] Attempting to build with Fyne CLI (includes custom Icon)...
fyne package -icon Icon.png -name ExcelSplitter
if %ERRORLEVEL% NEQ 0 (
    echo.
    echo [WARNING] Fyne CLI build failed or is not available.
    echo [2/2] Falling back to standard Go optimized build...
    echo (Note: Console window will be hidden, but icon will be default Go icon)
    echo.
    go build -ldflags "-s -w -H=windowsgui" -o ExcelSplitter.exe main.go
    if %ERRORLEVEL% EQU 0 (
        echo [SUCCESS] Application built successfully (Stripped & Console-Free)!
    ) else (
        echo [ERROR] Build failed. Please verify your Go installation.
    )
) else (
    echo [SUCCESS] Application built successfully with custom Icon!
)

echo.
pause