# 检查AI交易员是否获得了深度数据
# 使用方法: .\check_depth_data.ps1

Write-Host "`n=== 检查深度数据功能 ===" -ForegroundColor Cyan

# 查找最新的决策日志文件
$logFiles = Get-ChildItem decision_logs\*\*.json -ErrorAction SilentlyContinue | Sort-Object LastWriteTime -Descending

if (-not $logFiles) {
    Write-Host "❌ 未找到决策日志文件" -ForegroundColor Red
    Write-Host "   请确保交易员已经运行并产生决策记录" -ForegroundColor Yellow
    exit
}

$latestLog = $logFiles[0]
Write-Host "`n最新决策日志: $($latestLog.FullName)" -ForegroundColor Green
Write-Host "更新时间: $($latestLog.LastWriteTime)" -ForegroundColor Gray

# 读取JSON文件
try {
    $content = Get-Content $latestLog.FullName -Raw -Encoding UTF8 | ConvertFrom-Json
    
    # 检查是否包含深度数据
    $hasDepthData = $false
    $depthSection = ""
    
    if ($content.input_prompt) {
        if ($content.input_prompt -match "市场深度分析") {
            $hasDepthData = $true
            
            # 提取深度数据部分
            if ($content.input_prompt -match "(?s)市场深度分析.*?(?=\n##|$|---)") {
                $depthSection = $matches[0]
            }
        }
    }
    
    if ($hasDepthData) {
        Write-Host "`n✅ 深度数据已包含在AI prompt中！" -ForegroundColor Green
        
        if ($depthSection) {
            Write-Host "`n深度数据内容预览:" -ForegroundColor Yellow
            Write-Host "─────────────────────────────────────" -ForegroundColor Gray
            
            # 显示前500个字符
            $preview = $depthSection.Substring(0, [Math]::Min(500, $depthSection.Length))
            Write-Host $preview -ForegroundColor White
            
            if ($depthSection.Length -gt 500) {
                Write-Host "... (还有 $($depthSection.Length - 500) 个字符)" -ForegroundColor Gray
            }
            
            Write-Host "─────────────────────────────────────" -ForegroundColor Gray
            
            # 统计信息
            $symbolCount = ([regex]::Matches($depthSection, "### .*? - Order Book Analysis")).Count
            Write-Host "`n包含深度数据的币种数量: $symbolCount" -ForegroundColor Cyan
        }
    } else {
        Write-Host "`n❌ 未找到深度数据" -ForegroundColor Red
        Write-Host "   可能原因:" -ForegroundColor Yellow
        Write-Host "   1. 深度数据获取失败（检查控制台日志）" -ForegroundColor Yellow
        Write-Host "   2. API请求失败（网络问题或API限制）" -ForegroundColor Yellow
        Write-Host "   3. 这是旧的决策记录（深度数据功能未启用时）" -ForegroundColor Yellow
    }
    
    # 显示其他信息
    Write-Host "`n决策信息:" -ForegroundColor Cyan
    Write-Host "  周期: #$($content.cycle_number)" -ForegroundColor Gray
    Write-Host "  时间: $($content.timestamp)" -ForegroundColor Gray
    Write-Host "  成功: $(if ($content.success) { '是' } else { '否' })" -ForegroundColor Gray
    
    if ($content.error_message) {
        Write-Host "  错误: $($content.error_message)" -ForegroundColor Red
    }
    
} catch {
    Write-Host "`n❌ 解析JSON文件失败: $_" -ForegroundColor Red
}

Write-Host "`n提示: 查看完整验证指南请参考 custom/market_depth/验证指南.md" -ForegroundColor Gray

