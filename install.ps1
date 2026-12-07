# dstt installer for Windows (PowerShell)
# - Inside a cloned repo with Go installed: builds from source.
# - Otherwise: downloads the latest release binary from GitHub.
$ErrorActionPreference = "Stop"

$Repo = "Kazonix207/DSTtools"
$Dir = if ($env:DSTT_INSTALL_DIR) { $env:DSTT_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "dstt" }
New-Item -ItemType Directory -Force -Path $Dir | Out-Null
$Exe = Join-Path $Dir "dstt.exe"

# A running dstt.exe can't be overwritten, but it can be renamed
if (Test-Path $Exe) { Move-Item -Force $Exe "$Exe.old" }

$inRepo = (Test-Path "go.mod") -and (Select-String -Path "go.mod" -Pattern '^module .*dstt' -Quiet)
if ($inRepo -and (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "[INFO] Building dstt from source..." -ForegroundColor Cyan
    $ver = "dev"
    try { $t = git describe --tags --abbrev=0 2>$null; if ($t) { $ver = $t.TrimStart("v") } } catch {}
    go build -ldflags "-s -w -X main.Version=$ver" -o $Exe .
    if ($LASTEXITCODE -ne 0) { throw "Build failed." }
} else {
    $arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
    Write-Host "[INFO] Downloading dstt_windows_$arch.exe from GitHub..." -ForegroundColor Cyan
    Invoke-WebRequest "https://github.com/$Repo/releases/latest/download/dstt_windows_$arch.exe" -OutFile $Exe
}

# Add install dir to the user's PATH
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (($userPath -split ";") -notcontains $Dir) {
    $newPath = if ($userPath) { "$userPath;$Dir" } else { $Dir }
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    Write-Host "[WARN] Added $Dir to PATH. Open a NEW terminal." -ForegroundColor Yellow
}

Write-Host "[ OK ] Installed: $Exe" -ForegroundColor Green
Write-Host "       Try: dstt help"
