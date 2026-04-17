@echo off
echo ========================================
echo   地图瓦片下载器 - Web UI
echo ========================================
echo.
echo 正在启动Web服务器...
echo 启动后请在浏览器中访问: http://localhost:8080
echo.
echo 按 Ctrl+C 可以停止服务器
echo ========================================
echo.

tiler.exe -web

pause
