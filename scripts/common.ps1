# 其他腳本共用的函式。

$ProjectRoot = Split-Path -Parent $PSScriptRoot

# 找出 go.exe。剛安裝完 Go 時,舊的終端機視窗 PATH 還沒更新,所以再找預設安裝位置。
function Find-Go {
    $command = Get-Command go -ErrorAction SilentlyContinue
    if ($command) { return $command.Source }
    $default = Join-Path $env:ProgramFiles 'Go\bin\go.exe'
    if (Test-Path $default) { return $default }
    throw '找不到 Go。請安裝 Go(https://go.dev/dl/)後重新開啟終端機。'
}

# 外部程式失敗時 PowerShell 不會自動停止,用這個函式檢查。
function Assert-Success([string]$Step) {
    if ($LASTEXITCODE -ne 0) { throw "$Step 失敗(結束碼 $LASTEXITCODE)" }
}
