# 啟動系統。
#   .\start.ps1              只有這台電腦可以連(http)
#   .\start.ps1 -Lan         讓同一個 Wi-Fi 的平板也能連(自動使用 https)
#   .\start.ps1 -Demo        使用示範資料(另一個資料庫,不影響正式資料)
#   .\start.ps1 -Build       先重新打包再啟動(改過程式或更新版本後使用)
# 停止:在這個視窗按 Ctrl+C(會先做一次備份)。
param(
    [switch]$Lan,
    [switch]$Demo,
    [switch]$Build,
    [ValidateRange(1, 65535)][int]$Port = 8080
)
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\scripts\common.ps1"

$exe = "$ProjectRoot\bin\snackpos.exe"
if ($Build -or -not (Test-Path $exe)) {
    & "$ProjectRoot\build.ps1"
}

$db = "$ProjectRoot\data\snackpos.db"
if ($Demo) {
    $db = "$ProjectRoot\data\demo.db"
    if (-not (Test-Path $db)) {
        $go = Find-Go
        Push-Location "$ProjectRoot\backend"
        try {
            & $go run ./cmd/demodata -db $db
            Assert-Success '產生示範資料'
        } finally {
            Pop-Location
        }
    }
}

$arguments = @('-db', $db)
if ($Lan) {
    # 帳號密碼會在網路上傳送,開放區域網路時一律用 HTTPS。
    $arguments += '-addr', ":$Port", '-tls'
} else {
    $arguments += '-addr', "127.0.0.1:$Port"
}
& $exe @arguments
