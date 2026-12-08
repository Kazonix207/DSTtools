# dstt installer for Windows (PowerShell)
# - Inside a cloned repo with Go installed: builds from source.
# - Otherwise: downloads the latest release binary from GitHub.
$ErrorActionPreference = "Stop"

# Older PowerShell (5.1) may default to old TLS versions
try { [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12 } catch {}
# Progress bar makes Invoke-WebRequest extremely slow on PS 5.1
$ProgressPreference = "SilentlyContinue"

$Repo = "Kazonix207/DSTtools"
$Dir = if ($env:DSTT_INSTALL_DIR) { $env:DSTT_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "dstt" }
New-Item -ItemType Directory -Force -Path $Dir | Out-Null
$Exe = Join-Path $Dir "dstt.exe"
$Old = "$Exe.old"

# A running dstt.exe can't be overwritten, but it can be renamed
$hadOld = $false
if (Test-Path $Exe) { Move-Item -Force $Exe $Old; $hadOld = $true }

function Restore-Old {
    if ($hadOld -and -not (Test-Path $Exe) -and (Test-Path $Old)) { Move-Item -Force $Old $Exe }
}

function Download-File($Url, $OutFile) {
    # 1) curl.exe (built into Windows 10/11) - handles TLS renegotiation / proxies better
    $curl = Get-Command curl.exe -ErrorAction SilentlyContinue
    if ($curl) {
        & curl.exe -L --fail -sS --retry 3 --retry-delay 2 -o $OutFile $Url
        if ($LASTEXITCODE -eq 0 -and (Test-Path $OutFile) -and ((Get-Item $OutFile).Length -gt 0)) { return }
        Write-Host "[WARN] curl.exe failed, trying Invoke-WebRequest..." -ForegroundColor Yellow
        Remove-Item -Force $OutFile -ErrorAction SilentlyContinue
    }
    # 2) fallback: Invoke-WebRequest
    Invoke-WebRequest $Url -OutFile $OutFile -UseBasicParsing
}

$inRepo = (Test-Path "go.mod") -and (Select-String -Path "go.mod" -Pattern '^module .*dstt' -Quiet)
try {
    if ($inRepo -and (Get-Command go -ErrorAction SilentlyContinue)) {
        Write-Host "[INFO] Building dstt from source..." -ForegroundColor Cyan
        $ver = "dev"
        try { $t = git describe --tags --abbrev=0 2>$null; if ($t) { $ver = $t.TrimStart("v") } } catch {}
        go build -ldflags "-s -w -X main.Version=$ver" -o $Exe .
        if ($LASTEXITCODE -ne 0) { throw "Build failed." }
    } else {
        $arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
        $asset = "dstt_windows_$arch.exe"
        Write-Host "[INFO] Downloading $asset from GitHub..." -ForegroundColor Cyan
        Download-File "https://github.com/$Repo/releases/latest/download/$asset" $Exe
    }
} catch {
    Restore-Old
    Write-Host "[FAIL] $($_.Exception.Message)" -ForegroundColor Red
    Write-Host "       If GitHub is blocked, enable a system-wide VPN or download the .exe" -ForegroundColor Yellow
    Write-Host "       manually from https://github.com/$Repo/releases/latest and put it in $Dir" -ForegroundColor Yellow
    exit 1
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
