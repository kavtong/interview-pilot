# InterviewPilot - AI 面试官模拟系统

> 用 AI 模拟真实技术面试全流程 | TRAE x 脉脉「AI无限职场」SOLO 挑战赛参赛作品

---

## 项目简介

InterviewPilot 是一款基于大语言模型的智能面试模拟系统。它能够模拟真实面试官的对话风格，支持多种技术岗位的面试场景，提供在线代码编辑与实时代码评测功能，并在面试结束后生成多维度评估报告，帮助求职者高效备战技术面试。

---

## 功能特性

- 🤖 **AI 智能面试官**：基于大语言模型，模拟真实面试官的对话风格，支持根据候选人回答质量进行智能追问
- 💼 **多岗位支持**：覆盖 Go 后端、PHP 后端、前端开发等多种技术岗位
- 💻 **在线代码编辑器**：内置代码编辑区域，支持 Go / PHP / JavaScript 等主流语言
- ⚡ **实时代码评测**：提交代码后即时运行并展示测试结果
- 📊 **多维度评估报告**：技术能力、编码能力、系统设计、沟通表达四维评估，直观展示面试表现
- 🔐 **用户认证体系**：Token 认证，保障用户数据安全
- 🚀 **零外部依赖**：仅使用 Go 标准库，无需安装任何第三方包，一条命令即可运行

---

## 技术栈

| 技术 | 说明 |
|------|------|
| Go 1.18+ | 主开发语言，仅使用标准库 |
| net/http | HTTP 服务器（标准库） |
| encoding/json | JSON 序列化（标准库） |
| sync | 并发安全（标准库） |
| 内嵌 HTML/CSS/JS | 前端页面直接嵌入 Go 代码 |

> 💡 **设计理念**：本项目采用零外部依赖架构，所有代码仅使用 Go 标准库，前端页面内嵌在 Go 代码中。这意味着：
> - **无需 `go mod download`**：不会遇到网络依赖下载失败的问题
> - **无需 `npm install`**：没有独立的前端项目
> - **一条命令运行**：`go run main.go` 即可启动完整服务

---

## 快速开始

### 前提条件

仅需安装 **Go 1.18+**（你已经有 Go 1.25.5，完全满足）。

```bash
go version  # 确认 Go 已安装
```

### 启动步骤

```bash
# 1. 克隆项目
git clone https://github.com/你的用户名/interview-pilot.git
cd interview-pilot

# 2. 直接运行（无需下载任何依赖！）
go run main.go
```

看到以下输出表示启动成功：

```
✅ 数据文件加载完成
🚀 InterviewPilot AI面试官模拟系统 启动成功！
📋 访问 http://localhost:8080 开始使用
📖 API文档: http://localhost:8080/api/health
```

浏览器访问 **http://localhost:8080** 即可使用！

### 编译为二进制（可选）

```bash
go build -o server .
./server
```

---

## 项目目录结构

```
interview-pilot/
├── main.go                  # 整个项目只有一个文件！
├── go.mod                   # Go 模块定义（零依赖）
├── data/                    # JSON 数据文件存储目录（自动创建）
│   └── interview_data.json  # 用户/面试/报告数据
├── docs/                    # 文档目录
│   ├── 部署手册.md           # 部署指南
│   └── GitHub上传指南.md     # Git 使用指南
├── screenshots/             # 项目截图
├── README.md                # 项目说明（本文件）
└── 参赛帖子-最终版.md        # 参赛帖子内容
```

---

## 环境变量配置说明

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `SERVER_PORT` | 服务监听端口 | `8080` |

> 提示：当前版本所有功能开箱即用，无需额外配置。AI API Key 配置将在后续版本中支持。

---

## API 接口列表

### 认证接口

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/auth/register` | 用户注册 |
| POST | `/api/v1/auth/login` | 用户登录 |

### 用户接口（需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/user/profile` | 获取当前用户信息 |

### 面试接口（需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/interviews` | 创建面试 |
| GET | `/api/v1/interviews` | 获取面试列表 |
| GET | `/api/v1/interviews/:id` | 获取面试详情 |
| GET | `/api/v1/interviews/:id/report` | 获取面试评估报告 |

### 题目接口

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/questions` | 获取题目列表（支持按岗位、难度筛选） |

### 代码执行接口（需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/code/execute` | 提交代码并执行 |

### 健康检查

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/health` | 服务健康状态检查 |

---

## API 使用示例

```bash
# 健康检查
curl http://localhost:8080/api/health

# 注册用户
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test","email":"test@test.com","password":"123456"}'

# 登录（用返回的 token 替换下面的 YOUR_TOKEN）
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@test.com","password":"123456"}'

# 创建面试
curl -X POST http://localhost:8080/api/v1/interviews \
  -H "Content-Type: application/json" \
  -H "Authorization: YOUR_TOKEN" \
  -d '{"role_type":"go_backend","difficulty":"mid","duration_minutes":30}'

# 查看面试报告
curl http://localhost:8080/api/v1/interviews/1/report

# 获取题目列表
curl "http://localhost:8080/api/v1/questions?role_type=go_backend&difficulty=mid"
```

---

## 免费 AI API 配置指南

本系统兼容 OpenAI API 格式，推荐使用以下免费方案（后续版本将集成）：

### 推荐方案：智谱 AI GLM-4-Flash（永久免费）

[智谱 AI](https://open.bigmodel.cn/) 提供的 GLM-4-Flash 模型永久免费，完全兼容 OpenAI API 格式。

### 其他可选方案

| 提供商 | 免费模型 | API 地址格式 |
|--------|----------|-------------|
| 智谱 AI | GLM-4-Flash | `https://open.bigmodel.cn/api/paas/v4` |
| DeepSeek | DeepSeek-Chat | `https://api.deepseek.com/v1` |
| 阿里云百炼 | Qwen-Turbo | `https://dashscope.aliyuncs.com/compatible-mode/v1` |

---

## 参赛信息

本项目为 **TRAE x 脉脉「AI无限职场」SOLO 挑战赛** 参赛作品。

---

## License

[MIT](./LICENSE)
