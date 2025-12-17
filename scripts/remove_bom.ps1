# 移除脚本文件的 BOM（字节顺序标记）
# 使用方法: .\scripts\remove_bom.ps1 script.sh

param(
    [Parameter(Mandatory=$true)]
    [string]$FilePath
)

if (-not (Test-Path $FilePath)) {
    Write-Host "错误: 文件不存在: $FilePath" -ForegroundColor Red
    exit 1
}

# 读取文件内容（自动移除 BOM）
$content = Get-Content $FilePath -Raw -Encoding UTF8

# 保存为无 BOM 的 UTF-8
[System.IO.File]::WriteAllText($FilePath, $content, [System.Text.UTF8Encoding]::new($false))

Write-Host "✓ 已移除 BOM: $FilePath" -ForegroundColor Green








