param(
    [switch]$Run,
    [switch]$All
)

$ErrorActionPreference = "Stop"
$projectRoot = Split-Path -Parent $PSScriptRoot
Set-Location $projectRoot

$version = "0.0.0"
$versionFile = Join-Path $projectRoot "VERSION"
if (Test-Path $versionFile) {
    $version = (Get-Content $versionFile -Raw).Trim().TrimStart("v")
}
$buildTime = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
$ldflagsValue = "-X main.appVersion=$version -X 'main.buildTime=$buildTime'"
$src = "./cmd/omnidev-agent"
$binDir = Join-Path $projectRoot "bin"
New-Item -ItemType Directory -Force -Path $binDir | Out-Null

function Build-One {
    param([string]$GoOS, [string]$GoArch, [string]$OutPath)
    Write-Host "Building ${GoOS}/${GoArch} -> $OutPath" -ForegroundColor Yellow
    $env:GOOS = $GoOS
    $env:GOARCH = $GoArch
    $env:CGO_ENABLED = "0"
    go build -ldflags $ldflagsValue -o $OutPath $src
    if ($LASTEXITCODE -ne 0) { throw "build failed: ${GoOS}/${GoArch}" }
}

Write-Host "=== omnidev-agent Build (v$version) ===" -ForegroundColor Cyan

if ($All) {
    $matrix = @(
        @{ OS = "linux"; Arch = "amd64"; Ext = "" },
        @{ OS = "linux"; Arch = "arm64"; Ext = "" },
        @{ OS = "darwin"; Arch = "amd64"; Ext = "" },
        @{ OS = "darwin"; Arch = "arm64"; Ext = "" },
        @{ OS = "windows"; Arch = "amd64"; Ext = ".exe" },
        @{ OS = "windows"; Arch = "arm64"; Ext = ".exe" }
    )
    foreach ($t in $matrix) {
        $out = Join-Path $binDir ("omnidev-agent-{0}-{1}{2}" -f $t.OS, $t.Arch, $t.Ext)
        Build-One -GoOS $t.OS -GoArch $t.Arch -OutPath $out
    }
    Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
    Write-Host "`nAll 6 platforms built under $binDir" -ForegroundColor Green
    Get-ChildItem $binDir -Filter "omnidev-agent-*" | Format-Table Name, Length -AutoSize
    exit 0
}

# Native Windows build
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED -ErrorAction SilentlyContinue
$nativeOut = Join-Path $binDir "omnidev-agent.exe"
go build -ldflags $ldflagsValue -o $nativeOut $src

if ($LASTEXITCODE -eq 0) {
    Write-Host "Build successful: $nativeOut" -ForegroundColor Green
    if ($Run) {
        Write-Host "Starting omnidev-agent..." -ForegroundColor Cyan
        & $nativeOut
    }
} else {
    Write-Host "Build failed" -ForegroundColor Red
    exit 1
}
