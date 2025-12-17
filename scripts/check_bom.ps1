# Check for BOM in all .sh files
# Usage: .\scripts\check_bom.ps1

$files = Get-ChildItem -Path . -Filter *.sh -Recurse
$hasBOM = 0

foreach ($f in $files) {
    $bytes = [System.IO.File]::ReadAllBytes($f.FullName)
    if ($bytes.Length -ge 3 -and $bytes[0] -eq 0xEF -and $bytes[1] -eq 0xBB -and $bytes[2] -eq 0xBF) {
        Write-Host "BOM found: $($f.Name)" -ForegroundColor Red
        $hasBOM++
    }
    else {
        Write-Host "OK: $($f.Name)" -ForegroundColor Green
    }
}

if ($hasBOM -eq 0) {
    Write-Host "`nAll files are OK - no BOM found!" -ForegroundColor Green
}
else {
    Write-Host "`nFound $hasBOM file(s) with BOM. Run fix_all_bom.ps1 to fix." -ForegroundColor Yellow
}








