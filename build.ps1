# 打包前端並編譯成單一執行檔 bin\snackpos.exe
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\scripts\common.ps1"
$go = Find-Go

Push-Location "$ProjectRoot\frontend"
try {
    if (-not (Test-Path 'node_modules')) {
        Write-Host '安裝前端套件…'
        npm.cmd ci
        Assert-Success 'npm ci'
    }
    Write-Host '打包前端…'
    npm.cmd run build
    Assert-Success '前端打包'
} finally {
    Pop-Location
}

Push-Location "$ProjectRoot\backend"
try {
    Write-Host '編譯後端…'
    & $go build -o "$ProjectRoot\bin\snackpos.exe" ./cmd/server
    Assert-Success 'go build'
} finally {
    Pop-Location
}
Write-Host "完成:$ProjectRoot\bin\snackpos.exe"
