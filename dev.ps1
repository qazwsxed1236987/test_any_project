# 開發模式:後端開在新視窗,前端(Vite)在目前視窗,改 .vue 檔會立即更新。
#   .\dev.ps1          開 http://localhost:5173
# 改了 Go 程式後,到後端視窗按 Ctrl+C,再按「上」鍵和 Enter 重新執行。
# 開發模式只開放本機;平板連線請用 .\start.ps1 -Lan(HTTPS)。
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\scripts\common.ps1"
$go = Find-Go

if (-not (Test-Path "$ProjectRoot\frontend\node_modules")) {
    Push-Location "$ProjectRoot\frontend"
    try {
        npm.cmd ci
        Assert-Success 'npm ci'
    } finally {
        Pop-Location
    }
}

$backend = "& '$go' run ./cmd/server -db ../data/snackpos.db"
Start-Process powershell.exe -WorkingDirectory "$ProjectRoot\backend" `
    -ArgumentList '-NoExit', '-Command', $backend

Push-Location "$ProjectRoot\frontend"
try {
    npm.cmd run dev
} finally {
    Pop-Location
}
