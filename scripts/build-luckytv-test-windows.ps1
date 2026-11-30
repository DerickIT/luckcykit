[CmdletBinding()]
param(
    [switch]$Clean,
    [switch]$SkipZip,
    [switch]$SkipFrontendInstall,
    [string]$Output = ""
)

$ErrorActionPreference = "Stop"
try { [Console]::OutputEncoding = [System.Text.Encoding]::UTF8 } catch { }
$repoRoot = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot ".."))
$webDir = Join-Path $repoRoot "web"
$backendDir = Join-Path $repoRoot "backend"
$desktopDir = Join-Path $backendDir "cmd\desktop"
$binDir = Join-Path $desktopDir "build\bin"
$distRoot = if ($Output) { [System.IO.Path]::GetFullPath($Output) } else { Join-Path $repoRoot "dist\LuckyTV-test-win-x64" }
$zipPath = "$distRoot.zip"

function Write-Step([string]$Message) {
    Write-Host "==> $Message" -ForegroundColor Cyan
}

function Require-Command([string]$Name) {
    $command = Get-Command $Name -ErrorAction SilentlyContinue
    if (-not $command) {
        throw "找不到命令 '$Name'。请先安装并加入 PATH。"
    }
    return $command.Source
}

function Invoke-Native([string]$FilePath, [string[]]$ArgumentList, [string]$WorkingDirectory = "") {
    Push-Location $WorkingDirectory
    try {
        & $FilePath @ArgumentList
        if ($LASTEXITCODE -ne 0) {
            throw "$FilePath 退出码 $LASTEXITCODE"
        }
    }
    finally {
        Pop-Location
    }
}

function Find-Gcc {
    $candidates = @()
    if ($env:CC) { $candidates += $env:CC }
    $fromPath = Get-Command gcc -ErrorAction SilentlyContinue
    if ($fromPath) { $candidates += $fromPath.Source }
    $candidates += @(
        "C:\msys64\ucrt64\bin\gcc.exe",
        "C:\msys64\mingw64\bin\gcc.exe",
        "C:\mingw64\bin\gcc.exe",
        "C:\TDM-GCC-64\bin\gcc.exe",
        (Join-Path ${env:ProgramFiles} "mingw64\bin\gcc.exe"),
        (Join-Path ${env:USERPROFILE} "scoop\apps\gcc\current\bin\gcc.exe")
    )
    foreach ($candidate in $candidates) {
        if ($candidate -and (Test-Path -LiteralPath $candidate -PathType Leaf)) {
            return [System.IO.Path]::GetFullPath($candidate)
        }
    }
    throw "找不到 GCC。go-sqlite3 必须使用 CGO；请安装 MinGW/GCC，或设置 CC。"
}

function Find-NodeRuntime {
    $candidates = @()
    if ($env:LUCKYTV_NODE_RUNTIME) { $candidates += $env:LUCKYTV_NODE_RUNTIME }
    $existingBundle = Join-Path $binDir "agent-host\runtime"
    if (Test-Path (Join-Path $existingBundle "node.exe")) { $candidates += $existingBundle }
    $nodeCommand = Get-Command node -ErrorAction SilentlyContinue
    if ($nodeCommand) { $candidates += (Split-Path -Parent $nodeCommand.Source) }
    $candidates += @(
        "D:\Code\Node\nodejs",
        (Join-Path $env:LOCALAPPDATA "nodejs")
    )
    $seen = @{}
    foreach ($candidate in $candidates) {
        if (-not $candidate) { continue }
        $candidate = [System.IO.Path]::GetFullPath($candidate)
        if ($seen[$candidate]) { continue }
        $seen[$candidate] = $true
        $node = Join-Path $candidate "node.exe"
        if (-not (Test-Path -LiteralPath $node -PathType Leaf)) { continue }
        $version = (& $node -p "process.versions.node").Trim()
        if ($version -eq "26.13.1") {
            return $candidate
        }
        Write-Host "    忽略 Node $version：agent-host 发布包要求 26.13.1 ($candidate)" -ForegroundColor DarkGray
    }
    throw "找不到 Node 26.13.1 runtime。请设置 LUCKYTV_NODE_RUNTIME 指向包含 node.exe 的目录。"
}

function Copy-FrontendDist {
    $source = Join-Path $webDir "dist"
    $target = Join-Path $desktopDir "frontend\dist"
    if (-not (Test-Path (Join-Path $source "index.html"))) {
        throw "web/dist/index.html 不存在，前端构建失败或未运行。"
    }
    Remove-Item $target -Recurse -Force -ErrorAction SilentlyContinue
    New-Item $target -ItemType Directory -Force | Out-Null
    Copy-Item (Join-Path $source "*") $target -Recurse -Force
    New-Item (Join-Path $target ".gitkeep") -ItemType File -Force | Out-Null
}

function Write-Launcher {
    $launcher = Join-Path $distRoot "run-with-dev-data.cmd"
    @'
@echo off
setlocal
set "DATA=%~1"
if "%DATA%"=="" set "DATA=%~dp0..\..\.local\project-workbench-debug"
if not exist "%DATA%" set "DATA=%APPDATA%\LuckyTV"
if not exist "%DATA%" (
  echo 找不到数据目录：%DATA%
  echo 用法：run-with-dev-data.cmd "D:\path\to\data"
  pause
  exit /b 1
)
start "" "%~dp0LuckyTV.exe" --data-dir "%DATA%"
exit /b 0
'@ | Set-Content -LiteralPath $launcher -Encoding UTF8
}

function Stop-OutputProcesses([string]$Directory) {
    if (-not (Test-Path -LiteralPath $Directory)) { return }
    $prefix = ([System.IO.Path]::GetFullPath($Directory)).TrimEnd('\') + '\'
    try {
        $processes = @(Get-CimInstance Win32_Process -ErrorAction Stop | Where-Object {
            ($_.ExecutablePath -and $_.ExecutablePath.StartsWith($prefix, [System.StringComparison]::OrdinalIgnoreCase)) -or
            ($_.CommandLine -and $_.CommandLine.IndexOf($prefix, [System.StringComparison]::OrdinalIgnoreCase) -ge 0)
        })
        foreach ($process in $processes) {
            Write-Host "    停止旧测试包进程 PID=$($process.ProcessId) $($process.Name)" -ForegroundColor Yellow
            Stop-Process -Id $process.ProcessId -Force -ErrorAction SilentlyContinue
        }
    }
    catch {
        Write-Warning "无法检查旧测试包进程：$($_.Exception.Message)"
    }
}
function Make-Zip {
    if ($SkipZip) { return }
    Remove-Item $zipPath -Force -ErrorAction SilentlyContinue
    $tar = Join-Path $env:WINDIR "System32\tar.exe"
    if (Test-Path $tar) {
        & $tar -a -c -f $zipPath -C (Split-Path -Parent $distRoot) (Split-Path -Leaf $distRoot)
        if ($LASTEXITCODE -ne 0) { throw "创建 ZIP 失败" }
    }
    else {
        Compress-Archive -Path $distRoot -DestinationPath $zipPath -CompressionLevel Fastest
    }
}

$null = Require-Command "bun"
$null = Require-Command "go"
$gcc = Find-Gcc
$nodeRuntime = Find-NodeRuntime
# Go 的 CGO CC 解析会按空格切分命令；把 GCC 目录放入 PATH 后使用
# 无空格的 gcc.exe，避免 D:\Program Files\... 被截成 D:\Program。
$gccDir = Split-Path -Parent $gcc
$env:PATH = "$gccDir;$env:PATH"
$env:CC = "gcc.exe"
$env:CGO_ENABLED = "1"
$env:GOTOOLCHAIN = "local"
$env:WAILS_EXP_USE_WAKE = "1"
$env:LUCKYTV_NODE_RUNTIME = $nodeRuntime

Write-Step "Node runtime: $nodeRuntime"
Write-Step "GCC: $gcc"
Write-Step "构建前端"
if (-not $SkipFrontendInstall) {
    Invoke-Native "bun" @("install", "--frozen-lockfile") $webDir
}
Invoke-Native "bun" @("run", "build") $webDir
Copy-FrontendDist

Write-Step "构建 Wails Windows/amd64（CGO_ENABLED=1）"
Invoke-Native "go" @("run", "github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0", "build", "--targets", "windows/amd64") $backendDir

Write-Step "打包 agent-host"
$agentHostDestination = Join-Path $binDir "agent-host"
$mediaSource = Join-Path $agentHostDestination "media-runtime"
$mediaBackup = Join-Path ([System.IO.Path]::GetTempPath()) ("luckytv-media-backup-" + [guid]::NewGuid().ToString("N"))
if (Test-Path (Join-Path $mediaSource "ffmpeg.exe")) {
    Write-Step "暂存已有 FFmpeg/ffprobe runtime"
    Copy-Item $mediaSource $mediaBackup -Recurse -Force
}
Invoke-Native "bun" @(
    (Join-Path $repoRoot "scripts\package-agent-host.mjs"),
    "windows/amd64",
    $agentHostDestination,
    "--replace"
) $repoRoot

$mediaDestination = Join-Path $agentHostDestination "media-runtime"
if (Test-Path (Join-Path $mediaBackup "ffmpeg.exe")) {
    Write-Step "恢复已有 FFmpeg/ffprobe runtime"
    New-Item $mediaDestination -ItemType Directory -Force | Out-Null
    Copy-Item (Join-Path $mediaBackup "*") $mediaDestination -Recurse -Force
    Remove-Item $mediaBackup -Recurse -Force
}
elseif (-not (Test-Path (Join-Path $mediaDestination "ffmpeg.exe"))) {
    Write-Step "下载并校验 FFmpeg/ffprobe runtime"
    Invoke-Native "powershell" @(
        "-NoProfile",
        "-ExecutionPolicy",
        "Bypass",
        "-File",
        (Join-Path $repoRoot "scripts\package-media-runtime-windows.ps1"),
        "-Destination",
        $mediaDestination
    ) $repoRoot
}

$pluginSource = Join-Path $repoRoot "plugin-packages"
$pluginDestination = Join-Path $binDir "plugin-packages"
if (Test-Path $pluginSource) {
    New-Item $pluginDestination -ItemType Directory -Force | Out-Null
    Copy-Item (Join-Path $pluginSource "*") $pluginDestination -Recurse -Force
}

Stop-OutputProcesses $distRoot
Remove-Item $distRoot -Recurse -Force -ErrorAction SilentlyContinue
New-Item $distRoot -ItemType Directory -Force | Out-Null
Copy-Item (Join-Path $binDir "*") $distRoot -Recurse -Force
Write-Launcher
Make-Zip

$exe = Join-Path $distRoot "LuckyTV.exe"
$agentHostFile = Join-Path $distRoot "agent-host\server.mjs"
$node = Join-Path $distRoot "agent-host\runtime\node.exe"
foreach ($required in @($exe, $agentHostFile, $node, (Join-Path $distRoot "agent-host\media-runtime\ffmpeg.exe"), (Join-Path $distRoot "agent-host\media-runtime\ffprobe.exe"))) {
    if (-not (Test-Path $required -PathType Leaf)) { throw "构建产物缺少：$required" }
}
Write-Host "" 
Write-Host "构建完成" -ForegroundColor Green
Write-Host "目录：$distRoot"
if (-not $SkipZip) { Write-Host "ZIP：$zipPath" }
Write-Host "启动：$distRoot\run-with-dev-data.cmd"
Write-Host "SQLite：CGO_ENABLED=$env:CGO_ENABLED，CC=$env:CC"
