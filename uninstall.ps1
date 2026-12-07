# dstt uninstaller for Windows (PowerShell)
$ErrorActionPreference = "Stop"

$Dir = if ($env:DSTT_INSTALL_DIR) { $env:DSTT_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "dstt" }
$Exe = Join-Path $Dir "dstt.exe"

if ((Test-Path $Exe) -or (Test-Path "$Exe.old")) {
    foreach ($f in @($Exe, "$Exe.old")) {
        if (Test-Path $f) {
            try { Remove-Item -Force -ErrorAction Stop $f }
            catch {
                # File in use (dstt is running): rename it, it can be deleted later
                try { Move-Item -Force $f "$f.del" }
                catch { Write-Host "[WARN] Could not remove $f. Close any terminal running dstt and try again." -ForegroundColor Yellow }
            }
        }
    }
    Write-Host "[ OK ] Removed $Exe" -ForegroundColor Green
} else {
    Write-Host "[WARN] dstt not found in $Dir (set `$env:DSTT_INSTALL_DIR if you installed it elsewhere)." -ForegroundColor Yellow
}

# If the folder is now empty, remove it and its PATH entry
if ((Test-Path $Dir) -and -not (Get-ChildItem -Force $Dir)) {
    Remove-Item -Force $Dir
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($userPath) {
        $parts = $userPath -split ";" | Where-Object { $_ -and ($_ -ne $Dir) }
        [Environment]::SetEnvironmentVariable("Path", ($parts -join ";"), "User")
        Write-Host "[ OK ] Removed $Dir from PATH" -ForegroundColor Green
    }
}

Write-Host "[INFO] Your worlds and their *_backup_* folders in the Klei folder were not touched." -ForegroundColor Cyan
Write-Host "[ OK ] dstt uninstalled. Open a NEW terminal for PATH changes to apply." -ForegroundColor Green
