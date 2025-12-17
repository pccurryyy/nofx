# Linux 部署指南（完整版）

## 完整部署步骤

### 第一步：Windows 上编译和构建（Git Bash）

```bash
# 1. 编译后端（Linux 版本）
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0
go build -ldflags="-s -w" -o nofx-linux main.go

# 2. 构建前端（生产版本）
cd web
npm run build
cd ..

# 3. 验证文件已生成
ls -lh nofx-linux
ls -lh web/dist/index.html

# 4. 传输文件到服务器（替换为你的服务器IP）
scp nofx-linux root@54.249.217.167:/root/workspace/nofxai
scp -r web/dist root@54.249.217.167:/root/workspace/nofxai
scp -r prompts root@54.249.217.167:/root/workspace/nofxai
[ -f config.json ] && scp config.json root@54.249.217.167:/root/workspace/nofxai/
```

### 第二步：服务器上部署

```bash
# 1. SSH 连接到服务器
ssh root@你的服务器IP

# 2. 检查 MySQL 是否已安装
mysql --version
# 或者
which mysql
# 或者
systemctl status mysql

# 如果已安装，会显示版本信息或服务状态
# 如果未安装，会显示 "command not found" 或 "Unit mysql.service could not be found"

# 3. 安装 MySQL（如果还没安装）
if ! command -v mysql &> /dev/null; then
    echo "MySQL 未安装，开始安装..."
    sudo apt update
    sudo apt install -y mysql-server
else
    echo "MySQL 已安装，版本：$(mysql --version)"
fi

# 4. 启动 MySQL 服务
sudo systemctl start mysql
sudo systemctl enable mysql

# 5. 检查 MySQL 服务状态
sudo systemctl status mysql

# 6. 创建数据库和用户（可选：创建专用用户）
mysql -u root -p << 'EOF'
CREATE DATABASE IF NOT EXISTS nofx DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
# 如果需要创建专用用户（可选）
# CREATE USER 'nofx'@'localhost' IDENTIFIED BY '你的密码';
# GRANT ALL PRIVILEGES ON nofx.* TO 'nofx'@'localhost';
# FLUSH PRIVILEGES;
SHOW DATABASES;
EOF

# 7. 进入项目目录（如果不存在则创建）
mkdir -p /root/workspace/nofxai
cd /root/workspace/nofxai

# 8. 设置可执行文件
mv nofx-linux nofx
chmod +x nofx

# 9. 创建 .env 文件（替换为你的实际配置）
cat > .env << 'EOF'
BINANCE_TESTNET=1
DATA_ENCRYPTION_KEY=你的密钥
JWT_SECRET=你的密钥
MYSQL_DSN=root:密码@tcp(127.0.0.1:3306)/nofx?charset=utf8mb4&parseTime=True&loc=Local
EOF
chmod 600 .env

# 10. 创建启动脚本
cat > start.sh << 'EOF'
#!/bin/bash
set -a
source .env
set +a
./nofx
EOF
chmod +x start.sh

# 11. 配置防火墙（允许 SSH 访问，8080 端口可选）
sudo ufw allow 22/tcp    # SSH端口（必须保留）
# 注意：8080 端口不需要公网开放，使用 SSH 隧道连接
sudo ufw allow 22/tcp
sudo ufw status

# 12. 启动后端服务
nohup ./start.sh > nofx.log 2>&1 &

# 13. 检查服务状态
ps aux | grep nofx
curl http://localhost:8080/api/health

# 12. 获取服务器公网IP
curl ifconfig.me
```

### 第三步：验证部署

```bash
# 在服务器上检查
# 1. 检查后端进程
ps aux | grep nofx

# 2. 检查端口监听
netstat -tulpn | grep :8080

# 3. 测试后端API
curl http://localhost:8080/api/health
```

**访问地址：**
- 后端API（本地测试）：`http://localhost:8080/api/health`
- 前端访问：通过本地开发环境连接（见下方"本地运行前端"部分）

## 使用 systemd 管理服务（可选）

```bash
# 1. 创建 systemd 服务文件
sudo tee /etc/systemd/system/nofx.service > /dev/null << 'EOF'
[Unit]
Description=NOFX AI Trading System
After=network.target mysql.service
Requires=mysql.service

[Service]
Type=simple
User=root
WorkingDirectory=/root/workspace/nofxai
EnvironmentFile=/root/workspace/nofxai/.env
ExecStart=/root/workspace/nofxai/nofx
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOF

# 2. 启用并启动服务
sudo systemctl daemon-reload
sudo systemctl enable nofx
sudo systemctl start nofx

# 3. 查看服务状态
sudo systemctl status nofx
sudo journalctl -u nofx -f
```

## 每次运行前的检查清单

### 首次部署后，每次运行前执行：

```bash
# 1. SSH 连接到服务器
ssh root@54.249.217.167

# 2. 检查 MySQL 是否运行
sudo systemctl status mysql
# 如果未运行，启动：sudo systemctl start mysql

# 3. 检查后端是否运行
ps aux | grep nofx | grep -v grep
# 如果未运行，启动：
cd /root/workspace/nofxai
nohup ./start.sh > nofx.log 2>&1 &

# 4. 验证服务正常
curl http://localhost:8080/api/health
```

### 如果更新了代码，需要重新部署：

**在 Windows 上：**
```bash
# 1. 重新编译和构建
export GOOS=linux
export GOARCH=amd64
export CGO_ENABLED=0
go build -ldflags="-s -w" -o nofx-linux main.go
cd web && npm run build && cd ..

# 2. 停止服务器上的后端
ssh root@54.249.217.167 "pkill nofx"

# 3. 传输新文件
scp nofx-linux root@54.249.217.167:/root/workspace/nofxai/
scp -r web/dist root@54.249.217.167:/root/workspace/nofxai/web/
```

**在服务器上：**
```bash
# 4. 替换可执行文件
cd /root/workspace/nofxai
mv nofx-linux nofx
chmod +x nofx

# 5. 重启后端
nohup ./start.sh > nofx.log 2>&1 &
```

## 常用命令

```bash
# 查看日志
tail -f /root/workspace/nofxai/nofx.log

# 停止服务
pkill nofx

# 重启服务（如果使用 systemd）
sudo systemctl restart nofx

# 编辑配置
nano /root/workspace/nofxai/.env
chmod 600 /root/workspace/nofxai/.env

# 检查服务状态
ps aux | grep nofx | grep -v grep
sudo systemctl status mysql
```

## 本地运行前端（连接远程服务器后端）

**推荐方式：使用 SSH 隧道（无需开放服务器 8080 端口）**

### 步骤1：建立 SSH 隧道

在本地 Git Bash 中执行（保持终端窗口打开）：

```bash
ssh -L 8080:localhost:8080 root@54.249.217.167
```

**说明：**
- `-L 8080:localhost:8080`：将本地 8080 端口转发到服务器的 localhost:8080
- `root@54.249.217.167`：替换为你的服务器 IP
- **重要**：这个终端窗口需要保持打开，关闭后隧道会断开

### 步骤2：配置前端代理

修改 `web/vite.config.ts`：

```typescript
export default defineConfig({
  plugins: [react()],
  server: {
    host: '0.0.0.0',
    port: 3000,
    proxy: {
      '/api': {
        target: 'http://localhost:8080', // 通过 SSH 隧道连接
        changeOrigin: true,
      },
    },
  },
})
```

### 步骤3：启动前端

```bash
cd web
npm run dev
```

### 步骤4：访问前端

在浏览器中打开：`http://localhost:3000`

前端会通过 SSH 隧道连接到服务器后端。

### 工作流程

```
浏览器 (localhost:3000)
    ↓
前端 (Vite dev server)
    ↓
Vite proxy: /api → http://localhost:8080
    ↓
SSH 隧道 (本地 8080 → 服务器 localhost:8080)
    ↓
服务器后端 (54.249.217.167:8080)
```

### 优势

- ✅ **无需配置云服务器安全组**：不需要开放 8080 端口到公网
- ✅ **更安全**：通过 SSH 加密传输
- ✅ **本地开发方便**：修改代码立即生效（热重载）
- ✅ **适合开发和测试**：快速迭代和调试

### 注意事项

1. **保持 SSH 隧道窗口打开**：关闭后需要重新建立隧道
2. **如果本地 8080 端口被占用**：先关闭占用进程，或使用其他端口
3. **后台运行 SSH 隧道（可选）**：
   ```bash
   ssh -f -N -L 8080:localhost:8080 root@54.249.217.167
   ```
   - `-f`：后台运行
   - `-N`：不执行远程命令，只建立隧道

### 验证连接

在另一个终端测试：

```bash
# 测试通过隧道访问服务器后端
curl http://localhost:8080/api/health
```

如果返回 `{"status":"ok"}`，说明隧道工作正常。

## 服务器运行前端，本地通过 SSH 隧道访问

**适用场景：** 前端在服务器上运行（`npm run dev`），本地通过 SSH 隧道访问

### 步骤1：在服务器上运行前端

```bash
# SSH 到服务器
ssh root@43.206.234.144

# 进入 web 目录
cd /root/workspace/nofxai/web

# 启动前端开发服务器
npm run dev
# 或使用 screen 后台运行
screen -S web-dev
npm run dev
# 按 Ctrl+A 然后 D 退出 screen
```

### 步骤2：建立 SSH 隧道转发前端端口

在本地 Git Bash 中执行（保持终端窗口打开）：

```bash
# 转发 3001 端口（或实际运行的前端端口）
ssh -L 3001:localhost:3001 root@43.206.234.144
```

**说明：**
- `-L 3001:localhost:3001`：将本地 3001 端口转发到服务器的 localhost:3001
- `root@43.206.234.144`：替换为你的服务器 IP
- **重要**：这个终端窗口需要保持打开，关闭后隧道会断开

### 步骤3：后台运行 SSH 隧道（可选）

如果不想占用终端窗口：

```bash
# 后台运行 SSH 隧道
ssh -f -N -L 3001:localhost:3001 root@43.206.234.144
```

**参数说明：**
- `-f`：后台运行
- `-N`：不执行远程命令，只建立隧道

### 步骤4：访问前端

在浏览器中打开：`http://localhost:3001`

### 工作流程

```
浏览器 (localhost:3001)
    ↓
SSH 隧道 (本地 3001 → 服务器 localhost:3001)
    ↓
服务器前端 (Vite dev server :3001)
    ↓
Vite proxy: /api → http://localhost:8080
    ↓
服务器后端 (localhost:8080)
```

### 优势

- ✅ **无需配置云服务器安全组**：不需要开放 3001 端口到公网
- ✅ **更安全**：通过 SSH 加密传输
- ✅ **适合开发和测试**：服务器上运行，本地访问

### 验证连接

在本地 Git Bash 中测试：

```bash
# 测试通过隧道访问服务器前端
curl http://localhost:3001/
```

如果能看到 HTML 内容，说明隧道工作正常。

### 常见问题

**Q: 连接超时怎么办？**
A: 检查：
1. 服务器上前端是否正常运行：`ps aux | grep vite`
2. SSH 隧道是否建立：`netstat -ano | findstr 3001`（Windows）
3. 服务器端口是否监听：`netstat -tulpn | grep 3001`（服务器上）

**Q: 端口被占用怎么办？**
A: 
1. 检查占用进程：`netstat -ano | findstr 3001`
2. 使用其他端口：`ssh -L 3002:localhost:3001 root@43.206.234.144`
3. 然后访问：`http://localhost:3002`

## 生产环境部署：Nginx + 域名 + HTTPS

**适用场景：** 正式生产环境，需要域名和 HTTPS 加密访问

### 前置准备

1. **拥有一个域名**（例如：`example.com`）
2. **域名 DNS 解析已配置**（A 记录指向服务器公网 IP）

### 第一步：配置域名 DNS 解析

在你的域名服务商（如 Cloudflare、阿里云、腾讯云等）配置：

```
类型：A
主机记录：@ 或 www（或子域名如 app）
记录值：43.206.234.144（你的服务器公网 IP）
TTL：600（或默认）
```

**验证 DNS 解析：**
```bash
# 在本地执行
nslookup your-domain.com
# 或
dig your-domain.com
```

### 第二步：构建前端生产版本

在本地 Windows 上（Git Bash）：

```bash
# 进入前端目录
cd web

# 安装依赖（如果还没安装）
npm install

# 构建生产版本
npm run build

# 验证构建结果
ls -lh dist/
```

### 第三步：上传前端文件到服务器

```bash
# 打包前端文件
cd web
tar -czf dist.tgz dist/

# 上传到服务器
scp dist.tgz root@43.206.234.144:/root/workspace/nofxai/web/

# 清理本地文件
rm dist.tgz
```

### 第四步：在服务器上安装和配置 Nginx

```bash
# SSH 到服务器
ssh root@43.206.234.144

# 安装 Nginx
sudo apt update
sudo apt install -y nginx

# 解压前端文件
cd /root/workspace/nofxai/web
tar -xzf dist.tgz
rm dist.tgz

# 移动前端文件到 Nginx 目录（推荐）
sudo mkdir -p /var/www/nofx
sudo cp -r dist/* /var/www/nofx/
sudo chown -R www-data:www-data /var/www/nofx
sudo chmod -R 755 /var/www/nofx
```

### 第五步：创建 Nginx 配置文件

```bash
# 创建 Nginx 配置文件
sudo nano /etc/nginx/sites-available/nofx
```

**配置文件内容（替换 `your-domain.com` 为你的域名）：**

```nginx
# HTTP 服务器（80 端口）- 用于重定向到 HTTPS
server {
    listen 80;
    listen [::]:80;
    server_name your-domain.com www.your-domain.com;

    # 重定向所有 HTTP 请求到 HTTPS
    return 301 https://$server_name$request_uri;
}

# HTTPS 服务器（443 端口）
server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name your-domain.com www.your-domain.com;

    # SSL 证书配置（Certbot 会自动配置）
    ssl_certificate /etc/letsencrypt/live/your-domain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/your-domain.com/privkey.pem;
    
    # SSL 安全配置
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers 'ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384';
    ssl_prefer_server_ciphers off;
    ssl_session_cache shared:SSL:10m;
    ssl_session_timeout 10m;

    # 前端静态文件目录
    root /var/www/nofx;
    index index.html;

    # Gzip 压缩
    gzip on;
    gzip_vary on;
    gzip_min_length 1024;
    gzip_types text/plain text/css text/xml text/javascript application/x-javascript application/xml+rss application/javascript application/json;

    # 前端路由（SPA 支持）
    location / {
        try_files $uri $uri/ /index.html;
        
        # 静态资源缓存
        location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
            expires 1y;
            add_header Cache-Control "public, immutable";
        }
    }

    # API 代理到后端
    location /api/ {
        proxy_pass http://localhost:8080/api/;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # 增加超时时间（用于长时间运行的 API 调用）
        proxy_connect_timeout 300s;
        proxy_send_timeout 300s;
        proxy_read_timeout 300s;
    }

    # 健康检查端点
    location /health {
        return 200 "OK\n";
        add_header Content-Type text/plain;
        access_log off;
    }

    # 安全头
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "no-referrer-when-downgrade" always;
}
```

**保存文件：** 按 `Ctrl+X`，然后 `Y`，然后 `Enter`

### 第六步：启用 Nginx 配置

```bash
# 创建符号链接启用配置
sudo ln -sf /etc/nginx/sites-available/nofx /etc/nginx/sites-enabled/

# 删除默认配置（如果存在）
sudo rm -f /etc/nginx/sites-enabled/default

# 测试 Nginx 配置
sudo nginx -t

# 如果测试通过，重载 Nginx
sudo systemctl reload nginx
```

### 第七步：安装 Certbot 并申请 SSL 证书

```bash
# 安装 Certbot
sudo apt install -y certbot python3-certbot-nginx

# 申请 SSL 证书（自动配置 Nginx）
sudo certbot --nginx -d your-domain.com -d www.your-domain.com

# 按照提示操作：
# 1. 输入邮箱地址
# 2. 同意服务条款
# 3. 选择是否分享邮箱（可选）
# 4. Certbot 会自动配置 SSL 证书
```

**注意：** Certbot 会自动修改 Nginx 配置文件，添加 SSL 证书路径。

### 第八步：配置 SSL 证书自动续期

```bash
# 测试自动续期
sudo certbot renew --dry-run

# Certbot 会自动创建定时任务，证书到期前会自动续期
# 查看定时任务
sudo systemctl list-timers | grep certbot
```

### 第九步：配置防火墙和安全组

**服务器防火墙：**
```bash
# 允许 HTTP 和 HTTPS
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp

# 启用防火墙（如果还没启用）
sudo ufw enable

# 检查状态
sudo ufw status
```

**云服务商安全组：**
- AWS EC2：在安全组中开放 80 和 443 端口
- 阿里云：在安全组规则中开放 80 和 443 端口
- 其他云服务商：类似操作

### 第十步：验证部署

```bash
# 1. 检查 Nginx 状态
sudo systemctl status nginx

# 2. 检查后端是否运行
ps aux | grep nofx | grep -v grep

# 3. 测试 HTTP 重定向（应该重定向到 HTTPS）
curl -I http://your-domain.com

# 4. 测试 HTTPS
curl -I https://your-domain.com

# 5. 测试 API
curl https://your-domain.com/api/health
```

### 第十一步：在浏览器中访问

打开浏览器，访问：
```
https://your-domain.com
```

应该能看到：
- ✅ 地址栏显示锁图标（HTTPS）
- ✅ 前端页面正常加载
- ✅ API 请求正常工作

### 更新前端（后续部署）

每次更新前端时：

```bash
# 1. 本地构建
cd web
npm run build

# 2. 打包上传
tar -czf dist.tgz dist/
scp dist.tgz root@43.206.234.144:/root/workspace/nofxai/web/

# 3. 在服务器上更新
ssh root@43.206.234.144
cd /root/workspace/nofxai/web
tar -xzf dist.tgz
sudo cp -r dist/* /var/www/nofx/
sudo chown -R www-data:www-data /var/www/nofx
sudo systemctl reload nginx
```

### 常见问题排查

**1. SSL 证书申请失败**
```bash
# 检查域名解析
nslookup your-domain.com

# 检查 80 端口是否开放
sudo netstat -tulpn | grep 80

# 检查防火墙
sudo ufw status
```

**2. 502 Bad Gateway**
```bash
# 检查后端是否运行
ps aux | grep nofx

# 检查后端端口
curl http://localhost:8080/api/health

# 查看 Nginx 错误日志
sudo tail -f /var/log/nginx/error.log
```

**3. 静态文件 404**
```bash
# 检查文件权限
ls -la /var/www/nofx/

# 检查 Nginx 配置
sudo nginx -t

# 查看 Nginx 访问日志
sudo tail -f /var/log/nginx/access.log
```

### 安全建议

1. **定期更新 SSL 证书**：Certbot 会自动处理
2. **定期更新 Nginx**：`sudo apt update && sudo apt upgrade nginx`
3. **限制 API 访问**：可以在 Nginx 中配置 IP 白名单
4. **启用日志监控**：定期检查访问日志和错误日志
5. **配置备份**：定期备份 Nginx 配置和 SSL 证书

## 注意事项

- `.env` 文件不会自动创建，需要手动创建
- RSA 密钥会在首次启动时自动生成到 `secrets/` 目录
- 环境变量不支持通过前端网页配置
- 不要传输 `.env` 文件，在服务器上直接创建更安全
- **前端在本地运行，通过 SSH 隧道连接服务器后端**
- **每次开发前需要先建立 SSH 隧道**
