# 📚 文档索引

欢迎使用Tiler地图瓦片下载器！本文档索引帮助你快速找到需要的信息。

## 🚀 快速开始

### 我是新手，想快速上手
👉 **[QUICKSTART.md](QUICKSTART.md)** - 5分钟快速入门指南

### 我想看功能演示
👉 **[DEMO.md](DEMO.md)** - 各种使用场景的详细演示

### 我想了解Web UI
👉 **[README-WEB-UI.md](README-WEB-UI.md)** - Web UI版本说明

---

## 📖 详细文档

### 安装和部署
- **[INSTALL.md](INSTALL.md)** - 安装和部署指南
  - 预编译版本安装
  - 从源码编译
  - 系统服务配置
  - Docker部署
  - Nginx反向代理

### 使用指南
- **[USAGE-GUIDE.md](USAGE-GUIDE.md)** - 完整使用指南
  - Web UI使用方法
  - 命令行使用方法
  - 常用地图源URL
  - 参数配置说明
  - 故障排除
  - 高级技巧

### Web UI详解
- **[WEB-UI-README.md](WEB-UI-README.md)** - Web UI详细说明
  - 功能特性
  - 配置说明
  - API接口文档
  - 技术栈介绍

---

## 🔧 技术文档

### 项目信息
- **[README.md](README.md)** - 项目主页
  - 项目简介
  - 功能特性
  - 文档导航

- **[PROJECT-SUMMARY.md](PROJECT-SUMMARY.md)** - 项目总结
  - 完成情况
  - 技术架构
  - 新增文件清单
  - 未来展望

### 更新日志
- **[CHANGELOG-WEB-UI.md](CHANGELOG-WEB-UI.md)** - Web UI更新日志
  - 新增功能
  - 技术细节
  - API接口说明
  - 未来改进方向

---

## 📋 配置文件

### 示例配置
- **[conf.toml](conf.toml)** - 原始配置文件示例
- **[conf_demo.toml](conf_demo.toml)** - 演示配置文件
  - 南京市8-12级下载示例
  - 详细注释说明

---

## 🗺️ 按使用场景查找

### 场景1：我想用Web界面下载地图
1. 阅读 [QUICKSTART.md](QUICKSTART.md) 快速上手
2. 查看 [README-WEB-UI.md](README-WEB-UI.md) 了解功能
3. 参考 [DEMO.md](DEMO.md) 中的场景1

### 场景2：我想用命令行批量下载
1. 阅读 [USAGE-GUIDE.md](USAGE-GUIDE.md) 的命令行部分
2. 参考 [conf_demo.toml](conf_demo.toml) 配置文件
3. 查看 [DEMO.md](DEMO.md) 中的场景5

### 场景3：我想部署到服务器
1. 阅读 [INSTALL.md](INSTALL.md) 的高级部署部分
2. 配置系统服务或Docker
3. 设置Nginx反向代理

### 场景4：我想集成到自己的系统
1. 阅读 [WEB-UI-README.md](WEB-UI-README.md) 的API部分
2. 查看 [DEMO.md](DEMO.md) 中的API集成示例
3. 参考 [CHANGELOG-WEB-UI.md](CHANGELOG-WEB-UI.md) 的技术细节

### 场景5：我遇到了问题
1. 查看 [USAGE-GUIDE.md](USAGE-GUIDE.md) 的故障排除部分
2. 查看 [INSTALL.md](INSTALL.md) 的常见问题
3. 查看 [DEMO.md](DEMO.md) 中的常见问题

---

## 📊 按主题查找

### 地图源配置
- [USAGE-GUIDE.md](USAGE-GUIDE.md) - 常用地图源URL
- [DEMO.md](DEMO.md) - 各种地图源的使用示例

### 参数优化
- [USAGE-GUIDE.md](USAGE-GUIDE.md) - 参数配置说明
- [DEMO.md](DEMO.md) - 最佳实践

### API接口
- [WEB-UI-README.md](WEB-UI-README.md) - API接口文档
- [CHANGELOG-WEB-UI.md](CHANGELOG-WEB-UI.md) - API详细说明

### 性能优化
- [INSTALL.md](INSTALL.md) - 性能优化建议
- [DEMO.md](DEMO.md) - 性能测试场景

### 安全配置
- [INSTALL.md](INSTALL.md) - 网络和安全配置
- [USAGE-GUIDE.md](USAGE-GUIDE.md) - 合法使用说明

---

## 🎯 按用户类型查找

### 新手用户
1. ⭐ [QUICKSTART.md](QUICKSTART.md) - 必读
2. [README-WEB-UI.md](README-WEB-UI.md) - 了解功能
3. [DEMO.md](DEMO.md) - 场景1和2

### 进阶用户
1. [USAGE-GUIDE.md](USAGE-GUIDE.md) - 完整指南
2. [DEMO.md](DEMO.md) - 高级场景
3. [conf_demo.toml](conf_demo.toml) - 配置参考

### 系统管理员
1. [INSTALL.md](INSTALL.md) - 部署指南
2. [USAGE-GUIDE.md](USAGE-GUIDE.md) - 高级技巧
3. [WEB-UI-README.md](WEB-UI-README.md) - 技术栈

### 开发者
1. [PROJECT-SUMMARY.md](PROJECT-SUMMARY.md) - 项目架构
2. [CHANGELOG-WEB-UI.md](CHANGELOG-WEB-UI.md) - 技术细节
3. [WEB-UI-README.md](WEB-UI-README.md) - API文档
4. 源代码：server.go, task.go, main.go

---

## 📝 文档阅读顺序建议

### 路径1：快速上手（推荐新手）
```
QUICKSTART.md → README-WEB-UI.md → DEMO.md (场景1)
```
**时间**：15分钟  
**目标**：完成第一次下载

### 路径2：全面了解（推荐进阶用户）
```
README.md → QUICKSTART.md → USAGE-GUIDE.md → DEMO.md
```
**时间**：1小时  
**目标**：掌握所有功能

### 路径3：部署上线（推荐管理员）
```
README.md → INSTALL.md → USAGE-GUIDE.md → WEB-UI-README.md
```
**时间**：2小时  
**目标**：成功部署到服务器

### 路径4：开发集成（推荐开发者）
```
PROJECT-SUMMARY.md → CHANGELOG-WEB-UI.md → WEB-UI-README.md → 源代码
```
**时间**：3小时  
**目标**：理解架构并集成

---

## 🔍 快速查找

### 我想知道...

#### ...如何启动Web UI？
→ [QUICKSTART.md](QUICKSTART.md) 第1节

#### ...如何框选下载区域？
→ [README-WEB-UI.md](README-WEB-UI.md) 或 [DEMO.md](DEMO.md) 场景1

#### ...如何配置天地图Token？
→ [USAGE-GUIDE.md](USAGE-GUIDE.md) 常用地图源部分

#### ...如何批量下载多个城市？
→ [DEMO.md](DEMO.md) 场景5

#### ...如何部署到Linux服务器？
→ [INSTALL.md](INSTALL.md) Linux部署部分

#### ...如何使用API接口？
→ [WEB-UI-README.md](WEB-UI-README.md) API部分

#### ...如何解决429错误？
→ [USAGE-GUIDE.md](USAGE-GUIDE.md) 故障排除部分

#### ...如何创建自定义区域？
→ [DEMO.md](DEMO.md) 场景7

#### ...如何优化下载速度？
→ [USAGE-GUIDE.md](USAGE-GUIDE.md) 参数配置部分

#### ...如何在QGIS中使用下载的瓦片？
→ [DEMO.md](DEMO.md) 结果展示部分

---

## 📱 移动端访问

Web UI支持移动端浏览器访问：
1. 确保手机和电脑在同一网络
2. 使用电脑的IP地址访问（如 `http://192.168.1.100:8080`）
3. 在手机浏览器中操作

---

## 🌐 在线资源

### 相关工具
- **GeoJSON编辑器**：http://geojson.io
- **天地图开发者平台**：https://console.tianditu.gov.cn/
- **Mapbox开发者平台**：https://www.mapbox.com/

### GIS软件
- **QGIS**：https://qgis.org/
- **ArcGIS**：https://www.esri.com/
- **Leaflet**：https://leafletjs.com/

---

## 📞 获取帮助

### 文档没有解决我的问题？

1. **检查文档**
   - 使用Ctrl+F搜索关键词
   - 查看相关章节的"常见问题"部分

2. **查看示例**
   - [DEMO.md](DEMO.md) 包含多个实际场景
   - [conf_demo.toml](conf_demo.toml) 提供配置示例

3. **提交Issue**
   - 描述问题和复现步骤
   - 附上配置文件和错误信息
   - 说明系统环境

4. **社区讨论**
   - 项目讨论区
   - 相关技术论坛

---

## 📄 文档维护

### 文档版本
- **当前版本**：v0.2.0 (Web UI版本)
- **最后更新**：2024-01-01

### 文档贡献
欢迎改进文档：
- 修正错误
- 补充示例
- 翻译其他语言
- 添加新的使用场景

---

## 🎉 开始使用

**推荐从这里开始：**

👉 **[QUICKSTART.md](QUICKSTART.md)** - 5分钟快速入门

或者直接启动程序：
```bash
# Windows
start-web.bat

# Linux/Mac
./start-web.sh
```

然后访问 `http://localhost:8080` 开始你的地图下载之旅！

---

**祝使用愉快！** 🗺️✨
