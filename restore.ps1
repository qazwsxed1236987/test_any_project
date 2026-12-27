# 還原加密備份。請先停止系統。
#   .\restore.ps1                                列出可用的備份
#   .\restore.ps1 -File backups\xxxx.db.enc      還原指定備份
#   加上 -Demo 代表操作示範資料庫
# 原本的資料庫不會刪除,會改名保留在 data 資料夾。
param(
    [string]$File,
    [switch]$Demo,
    [string]$Key,   # 金鑰檔放在別處時使用(例如隨身碟上的複本)
    [switch]$Yes    # 不詢問直接執行
)
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot\scripts\common.ps1"

$exe = "$ProjectRoot\bin\snackpos.exe"
if (-not (Test-Path $exe)) { throw '找不到 bin\snackpos.exe,請先執行 .\build.ps1' }

$name = if ($Demo) { 'demo' } else { 'snackpos' }
$db = "$ProjectRoot\data\$name.db"

if (-not $File) {
    $backups = Get-ChildItem "$ProjectRoot\backups" -Filter "$name-*.db.enc" -ErrorAction SilentlyContinue |
        Sort-Object Name -Descending
    if (-not $backups) {
        Write-Host '還沒有任何備份。'
        return
    }
    Write-Host '可用的備份(新的在上面,檔名中的數字是 日期-時間):'
    $backups | ForEach-Object { Write-Host "  backups\$($_.Name)" }
    Write-Host "`n還原方式:  .\restore.ps1 -File backups\$($backups[0].Name)"
    return
}

if (-not (Test-Path $File)) { throw "找不到備份檔 $File" }
$arguments = @('restore', '-db', $db, '-file', (Resolve-Path $File).Path)
if ($Key) { $arguments += '-key', (Resolve-Path $Key).Path }

if (-not $Yes) {
    Write-Warning "即將用備份取代 $db(目前資料會改名保留)。備份時間點之後的訂單不會出現在還原後的資料中。"
    if ((Read-Host '輸入 yes 繼續') -ne 'yes') {
        Write-Host '已取消。'
        return
    }
}
& $exe @arguments
Assert-Success '還原'
