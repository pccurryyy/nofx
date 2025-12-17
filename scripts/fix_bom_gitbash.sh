#!/bin/bash
# 在 Git Bash 中移除所有 .sh 文件的 BOM
# 使用方法: bash scripts/fix_bom_gitbash.sh

echo "Checking and fixing BOM in all .sh files..."

fixed_count=0

# 查找所有 .sh 文件并修复
find . -name "*.sh" -type f | while read -r file; do
    if [ -f "$file" ]; then
        # 使用 sed 移除 BOM
        sed -i '1s/^\xEF\xBB\xBF//' "$file" 2>/dev/null
        
        # 检查是否还有 BOM（使用 head 和 od）
        bom_check=$(head -c 3 "$file" 2>/dev/null | od -An -tx1 2>/dev/null | tr -d ' \n')
        
        if [ "$bom_check" = "efbbbf" ]; then
            # 如果 sed 失败，使用 tail 方法
            tail -c +4 "$file" > "${file}.tmp" 2>/dev/null && mv "${file}.tmp" "$file" 2>/dev/null
            echo "Fixed: $file"
            ((fixed_count++))
        else
            echo "OK: $file"
        fi
    fi
done

echo ""
echo "Done! Fixed $fixed_count files"
