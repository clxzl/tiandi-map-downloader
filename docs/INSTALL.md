# 安装和部署指南

## 📦 获取程序

### 方式1：下载预编译版本（推荐）

从Release页面下载对应平台的预编译程序：
- Windows: `tiler_windows_amd64.zip`
- Linux: `tiler_linux_amd64.tar.gz`
- Mac: `tiler_darwin_amd64.tar.gz`

### 方式2：从源码编译

#### 前置要求
- Go 1.16 或更高版本
- Git

#### 编译步骤

```bash
# 1. 克隆仓库
git clone <repository-url>
cd tiler

# 2. 下载依赖
go mod download

# 3. 编译
# Windows
go build -o tiler.exe

# Linux/Mac
go build -o tiler

# 4. 验证
./tiler -h
```

## 🚀 快速部署

### Windows部署

1. **解压文件**
   ```
   解压下载的zip文件到任意目录
   例如：D:\tiler\
   ```

2. **启动Web UI**
   ```
   双击 start-web.bat
   或在命令行运行：
   tiler.exe -web
   ```

3. **访问界面**
   ```
   打开浏览器访问：http://localhost:8080
   ```

### Linux部署

1. **解压文件**
   ```bash
   tar -xzf tiler_linux_amd64.tar.gz
   cd tiler
   ```

2. **添加执行权限**
   ```bash
   chmod +x tiler
   chmod +x start-web.sh
   ```

3. **启动Web UI**
   ```bash
   ./start-web.sh
   # 或
   ./tiler -web
   ```

4. **访问界面**
   ```
   打开浏览器访问：http://localhost:8080
   ```

### Mac部署

1. **解压文件**
   ```bash
   tar -xzf tiler_darwin_amd64.tar.gz
   cd tiler
   ```

2. **添加执行权限**
   ```bash
   chmod +x tiler
   chmod +x start-web.sh
   ```

3. **启动Web UI**
   ```bash
   ./start-web.sh
   # 或
   ./tiler -web
   ```

4. **访问界面**
   ```
   打开浏览器访问：http://localhost:8080
   ```

## 🔧 高级部署

### 作为系统服务运行（Linux）

#### 使用systemd

1. **创建服务文件**
   ```bash
   sudo nano /etc/systemd/system/tiler.service
   ```

2. **添加以下内容**
   ```ini
   [Unit]
   Description=Tiler Map Downloader Web UI
   After=network.target

   [Service]
   Type=simple
   User=your-username
   WorkingDirectory=/path/to/tiler
   ExecStart=/path/to/tiler/tiler -web -port 8080
   Restart=on-failure
   RestartSec=10

   [Install]
   WantedBy=multi-user.target
   ```

3. **启动服务**
   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable tiler
   sudo systemctl start tiler
   sudo systemctl status tiler
   ```

4. **查看日志**
   ```bash
   sudo journalctl -u tiler -f
   ```

### 使用Nginx反向代理

1. **安装Nginx**
   ```bash
   # Ubuntu/Debian
   sudo apt install nginx

   # CentOS/RHEL
   sudo yum install nginx
   ```

2. **配置Nginx**
   ```bash
   sudo nano /etc/nginx/sites-available/tiler
   ```

3. **添加配置**
   ```nginx
   server {
       listen 80;
       server_name your-domain.com;

       location / {
           proxy_pass http://localhost:8080;
           proxy_http_version 1.1;
           proxy_set_header Upgrade $http_upgrade;
           proxy_set_header Connection 'upgrade';
           proxy_set_header Host $host;
           proxy_cache_bypass $http_upgrade;
           proxy_set_header X-Real-IP $remote_addr;
           proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
       }
   }
   ```

4. **启用配置**
   ```bash
   sudo ln -s /etc/nginx/sites-available/tiler /etc/nginx/sites-enabled/
   sudo nginx -t
   sudo systemctl restart nginx
   ```

### 使用Docker部署

1. **创建Dockerfile**
   ```dockerfile
   FROM golang:1.20-alpine AS builder

   WORKDIR /app
   COPY . .
   RUN go mod download
   RUN go build -o tiler

   FROM alpine:latest
   RUN apk --no-cache add ca-certificates
   WORKDIR /root/
   COPY --from=builder /app/tiler .
   COPY --from=builder /app/web ./web
   COPY --from=builder /app/geojson ./geojson

   EXPOSE 8080
   CMD ["./tiler", "-web"]
   ```

2. **构建镜像**
   ```bash
   docker build -t tiler:latest .
   ```

3. **运行容器**
   ```bash
   docker run -d \
     --name tiler \
     -p 8080:8080 \
     -v $(pwd)/output:/root/output \
     tiler:latest
   ```

4. **使用docker-compose**
   ```yaml
   version: '3'
   services:
     tiler:
       build: .
       ports:
         - "8080:8080"
       volumes:
         - ./output:/root/output
       restart: unless-stopped
   ```

   ```bash
   docker-compose up -d
   ```

## 🌐 网络配置

### 防火墙设置

#### Windows防火墙
```powershell
# 允许入站连接
netsh advfirewall firewall add rule name="Tiler Web UI" dir=in action=allow protocol=TCP localport=8080
```

#### Linux防火墙（UFW）
```bash
sudo ufw allow 8080/tcp
sudo ufw reload
```

#### Linux防火墙（firewalld）
```bash
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload
```

### 端口配置

默认端口：8080

修改端口：
```bash
# 使用其他端口
./tiler -web -port 9000
```

### 外网访问

⚠️ **安全警告**：将服务暴露到公网前，请考虑以下安全措施：

1. **使用HTTPS**
   - 配置SSL证书
   - 使用Let's Encrypt免费证书

2. **添加认证**
   - 使用Nginx基本认证
   - 或实现自定义认证系统

3. **限制访问**
   - 使用IP白名单
   - 配置防火墙规则

## 📁 目录结构

推荐的部署目录结构：

```
/opt/tiler/                 # 或 C:\Program Files\Tiler\
├── tiler                   # 主程序
├── web/                    # Web UI文件
│   ├── index.html
│   └── app.js
├── geojson/                # 区域边界文件
│   ├── global.geojson
│   ├── china.geojson
│   └── ...
├── output/                 # 下载输出目录
├── temp/                   # 临时文件目录
├── conf.toml               # 配置文件
├── start-web.sh            # 启动脚本
└── logs/                   # 日志目录（可选）
```

## 🔐 权限设置

### Linux/Mac权限

```bash
# 程序执行权限
chmod +x tiler

# 脚本执行权限
chmod +x start-web.sh

# 输出目录权限
chmod 755 output

# 临时目录权限
chmod 755 temp
```

### Windows权限

确保程序有以下权限：
- 读取web目录
- 读取geojson目录
- 写入output目录
- 写入temp目录
- 监听网络端口

## 🔍 验证安装

### 1. 检查程序版本
```bash
./tiler -h
```

应该显示帮助信息和版本号。

### 2. 测试Web服务
```bash
./tiler -web
```

应该显示：
```
[INFO] Starting Tiler in Web UI mode...
[INFO] Starting web server on http://localhost:8080
[INFO] Open your browser and visit: http://localhost:8080
```

### 3. 访问Web界面
打开浏览器访问 `http://localhost:8080`，应该看到地图界面。

### 4. 测试下载功能
1. 在地图上框选一个小区域
2. 设置较低的缩放级别（如0-5）
3. 点击"开始下载"
4. 检查output目录是否有文件生成

## ❓ 常见问题

### Q1: 端口被占用
```
Error: listen tcp :8080: bind: address already in use
```

**解决方案：**
```bash
# 使用其他端口
./tiler -web -port 9000

# 或查找占用端口的进程
# Windows
netstat -ano | findstr :8080

# Linux/Mac
lsof -i :8080
```

### Q2: 权限不足
```
Error: permission denied
```

**解决方案：**
```bash
# 添加执行权限
chmod +x tiler

# 或使用sudo运行（不推荐）
sudo ./tiler -web
```

### Q3: 找不到web目录
```
Error: open web/index.html: no such file or directory
```

**解决方案：**
- 确保web目录与程序在同一目录
- 检查目录结构是否完整

### Q4: 无法访问Web界面
```
浏览器显示：无法访问此网站
```

**解决方案：**
1. 检查程序是否正常运行
2. 检查防火墙设置
3. 尝试使用 `127.0.0.1:8080` 而不是 `localhost:8080`
4. 检查端口是否被占用

## 📊 性能优化

### 系统资源配置

**最低配置：**
- CPU: 1核
- 内存: 512MB
- 磁盘: 1GB可用空间

**推荐配置：**
- CPU: 2核或更多
- 内存: 2GB或更多
- 磁盘: 10GB或更多可用空间
- 网络: 稳定的互联网连接

### 并发设置

根据系统资源调整并发数：
- 1核CPU: workers=2-3
- 2核CPU: workers=4-6
- 4核CPU: workers=8-12

## 🔄 更新升级

### 更新程序

1. **备份数据**
   ```bash
   cp -r output output.backup
   cp conf.toml conf.toml.backup
   ```

2. **下载新版本**
   从Release页面下载最新版本

3. **替换程序**
   ```bash
   # 停止旧版本
   # 替换可执行文件
   # 启动新版本
   ```

4. **验证更新**
   ```bash
   ./tiler -h
   ```

## 📞 技术支持

如遇到安装问题：
1. 查看本文档
2. 查看 [QUICKSTART.md](QUICKSTART.md)
3. 查看 [USAGE-GUIDE.md](USAGE-GUIDE.md)
4. 提交Issue到项目仓库

---

**祝安装顺利！** 🎉
