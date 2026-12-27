# Go 學習腳本。在 learn 資料夾執行:  .\learn.ps1
param(
    [Parameter(Position = 0)][string]$Command = 'help',
    [Parameter(Position = 1)][int]$Number = 0
)
. "$PSScriptRoot\..\scripts\common.ps1"
$ErrorActionPreference = 'Continue'

function Find-Unit([string]$Root, [int]$N) {
    $pattern = '{0:D2}_*' -f $N
    Get-ChildItem "$PSScriptRoot\$Root" -Directory | Where-Object { $_.Name -like $pattern } | Select-Object -First 1
}

function Get-Unit([string]$Root, [int]$N) {
    $unit = Find-Unit $Root $N
    if (-not $unit) {
        Write-Host "找不到第 $N 課的 $Root。請用 .\learn.ps1 list 查看編號。" -ForegroundColor Yellow
        exit 1
    }
    return $unit
}

# 回傳每個練習是否通過
function Get-Progress($go) {
    foreach ($unit in Get-ChildItem "$PSScriptRoot\exercises" -Directory | Sort-Object Name) {
        & $go test "./exercises/$($unit.Name)" *> $null
        [pscustomobject]@{ Name = $unit.Name; Passed = ($LASTEXITCODE -eq 0) }
    }
}

function Show-Help {
    Write-Host @'
Go 學習腳本

  .\learn.ps1 list          列出所有課程
  .\learn.ps1 run 3         執行第 3 課範例(第 15 課會一併跑測試)
  .\learn.ps1 show 3        在畫面上顯示第 3 課原始碼
  .\learn.ps1 check 3       批改第 3 課練習
  .\learn.ps1 progress      查看全部練習進度
  .\learn.ps1 next          找出下一個還沒完成的練習
  .\learn.ps1 answer 3      顯示第 3 課參考解答(請先自己試過)

每一課的建議流程:run → 讀原始碼 → 改改看 → 寫練習 → check
課程說明請看 ..\docs\01_Go課程大綱.md
'@
}

Push-Location $PSScriptRoot
try {
    if ($Command -eq 'help') {
        Show-Help
        return
    }
    $go = Find-Go
    switch ($Command) {
        'list' {
            Get-ChildItem "$PSScriptRoot\lessons" -Directory | Sort-Object Name | ForEach-Object {
                $mark = if (Find-Unit 'exercises' ([int]$_.Name.Substring(0, 2))) { '(有練習)' } else { '' }
                Write-Host "  $($_.Name) $mark"
            }
        }
        'run' {
            $unit = Get-Unit 'lessons' $Number
            & $go run "./lessons/$($unit.Name)"
            if (Get-ChildItem $unit.FullName -Filter '*_test.go') {
                Write-Host "`n--- 執行測試 ---"
                & $go test -count=1 -v "./lessons/$($unit.Name)"
            }
        }
        'show' {
            $unit = Get-Unit 'lessons' $Number
            Get-ChildItem $unit.FullName -Recurse -Filter '*.go' | ForEach-Object {
                Write-Host "`n===== $($_.FullName) =====" -ForegroundColor Cyan
                Get-Content $_.FullName -Encoding UTF8
            }
        }
        'check' {
            $unit = Get-Unit 'exercises' $Number
            & $go test -count=1 -timeout 20s "./exercises/$($unit.Name)"
            if ($LASTEXITCODE -eq 0) {
                Write-Host "`n通過!第 $Number 課練習完成。" -ForegroundColor Green
            } else {
                Write-Host "`n還沒通過。讀上面的訊息(哪個測試、預期什麼、得到什麼),修改:" -ForegroundColor Yellow
                Write-Host "  $($unit.FullName)\exercise.go"
            }
        }
        'progress' {
            $results = @(Get-Progress $go)
            foreach ($r in $results) {
                if ($r.Passed) { Write-Host "  [完成] $($r.Name)" -ForegroundColor Green }
                else { Write-Host "  [    ] $($r.Name)" }
            }
            $done = @($results | Where-Object Passed).Count
            Write-Host "`n進度:$done / $($results.Count)"
        }
        'next' {
            $todo = Get-Progress $go | Where-Object { -not $_.Passed } | Select-Object -First 1
            if (-not $todo) {
                Write-Host '全部練習都完成了!接著看 ..\docs\03_動手改功能.md' -ForegroundColor Green
            } else {
                $n = [int]$todo.Name.Substring(0, 2)
                Write-Host "下一個練習:$($todo.Name)"
                Write-Host "  1. .\learn.ps1 run $n"
                Write-Host "  2. 編輯 $PSScriptRoot\exercises\$($todo.Name)\exercise.go"
                Write-Host "  3. .\learn.ps1 check $n"
            }
        }
        'answer' {
            $unit = Get-Unit 'solutions' $Number
            Get-Content "$($unit.FullName)\solution.go" -Encoding UTF8
        }
        default { Show-Help }
    }
} finally {
    Pop-Location
}
