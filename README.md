# 商品价格查询系统

一个基于 Go 后端和 React 前端的商品价格查询系统，支持从淘宝、京东、拼多多等平台搜索商品，并通过 AI 智能过滤找到最优价格。

## 功能特点

- 🔍 多平台商品搜索（淘宝、京东、拼多多）
- 🤖 AI 智能过滤（基于 DeepSeek API）
- 📊 Excel 文件导出
- 💰 价格排序和比较
- 🎯 关键词精准匹配

## 技术栈

- **后端**: Go + Gin Framework
- **前端**: React + Ant Design
- **AI**: DeepSeek API
- **数据导出**: Excel (xlsx)

## 快速开始

### 环境要求

- Go 1.21+
- Node.js 16+
- npm 或 yarn

### 后端启动

1. 安装依赖：

```bash
go mod download
```

2. 配置环境变量：

```bash
cp .env.example .env
# 编辑 .env 文件，添加必要的 API 密钥
```

3. 运行后端服务：

```bash
go run main.go
```

服务将在 http://localhost:8080 启动

### 前端启动

1. 进入前端目录：

```bash
cd frontend
```

2. 安装依赖：

```bash
npm install
```

3. 启动开发服务器：

```bash
npm start
```

应用将在 http://localhost:3000 打开

## 使用说明

1. **输入产品名称**：在搜索框中输入要查询的产品名称
2. **添加关键字**（可选）：添加产品细节关键字用于 AI 过滤，如"白色"、"256GB"、"Type-C"等
3. **启用 AI 过滤**（可选）：开启后将使用 DeepSeek AI 智能筛选最匹配的产品
4. **查看结果**：系统会显示搜索结果列表，支持按价格和销量排序
5. **下载 Excel**：可下载原始数据或 AI 过滤后的数据

## API 接口

### POST /api/search

搜索商品接口

请求体：

```json
{
  "productName": "iPhone 15",
  "keywords": ["白色", "256GB"],
  "useAI": true
}
```

响应：

```json
{
  "success": true,
  "message": "搜索完成",
  "products": [...],
  "rawFile": "raw_data_20240101_120000.xlsx",
  "filteredFile": "filtered_data_20240101_120000.xlsx"
}
```

### GET /api/download/:filename

下载 Excel 文件

## 项目结构

```
auto-price-query-system/
├── main.go                 # 主程序入口
├── go.mod                  # Go 模块配置
├── .env.example           # 环境变量示例
├── internal/              # 内部包
│   ├── api/              # API 路由
│   ├── handlers/         # 请求处理器
│   ├── models/           # 数据模型
│   └── services/         # 业务服务
│       ├── platforms.go  # 平台API调用
│       ├── ai.go         # AI服务
│       └── excel.go      # Excel生成
├── frontend/              # React前端
│   ├── src/
│   │   ├── App.js       # 主应用组件
│   │   ├── App.css      # 样式文件
│   │   └── index.js     # 入口文件
│   └── package.json     # 前端依赖
└── exports/              # Excel文件输出目录
```

## 注意事项

1. 当前使用模拟数据演示功能，实际部署需要接入真实的电商平台 API
2. DeepSeek API 需要申请 API Key 才能使用 AI 过滤功能
3. Excel 文件保存在 `exports` 目录下，请确保该目录有写入权限

## License

MIT
