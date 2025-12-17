# Remove BOM from all .sh files
# Usage: .\scripts\fix_all_bom.ps1

Write-Host "Checking and fixing BOM in all .sh files..." -ForegroundColor Yellow

$files = Get-ChildItem -Path . -Filter *.sh -Recurse

$fixedCount = 0
foreach ($file in $files) {
    try {
        # Read file content (auto-remove BOM)
        $content = Get-Content $file.FullName -Raw -Encoding UTF8
        
        # Save as UTF-8 without BOM
        [System.IO.File]::WriteAllText($file.FullName, $content, [System.Text.UTF8Encoding]::new($false))
        
        Write-Host "Fixed: $($file.FullName)" -ForegroundColor Green
        $fixedCount++
    }
    catch {
        Write-Host "Failed: $($file.FullName) - $($_.Exception.Message)" -ForegroundColor Red
    }
}

Write-Host "`nDone! Fixed $fixedCount files" -ForegroundColor Cyan

