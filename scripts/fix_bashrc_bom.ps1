# Fix BOM in .bashrc file
$bashrcPath = "$env:USERPROFILE\.bashrc"

if (Test-Path $bashrcPath) {
    Write-Host "Checking .bashrc for BOM..." -ForegroundColor Yellow
    
    # Read file content (auto-remove BOM)
    $content = Get-Content $bashrcPath -Raw -Encoding UTF8
    
    # Save as UTF-8 without BOM
    [System.IO.File]::WriteAllText($bashrcPath, $content, [System.Text.UTF8Encoding]::new($false))
    
    Write-Host "Fixed .bashrc BOM!" -ForegroundColor Green
} else {
    Write-Host ".bashrc not found" -ForegroundColor Yellow
}








