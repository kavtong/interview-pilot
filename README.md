# InterviewPilot - AI 面试官模拟系统

> 用 AI 模拟真实技术面试全流程 | TRAE x 脉脉「AI无限职场」SOLO 挑战赛参赛作品

---

## 项目简介

InterviewPilot 是一款基于大语言模型的智能面试模拟系统。它能够模拟真实面试官的对话风格，支持多种技术岗位的面试场景，提供在线代码编辑与实时代码评测功能，并在面试结束后生成多维度评估报告，帮助求职者高效备战技术面试。

---

## 功能特性

- 🤖 **AI 智能面试官**：基于大语言模型，模拟真实面试官的对话风格，支持根据候选人回答质量进行智能追问
- 💼 **多岗位支持**：覆盖 Go 后端、PHP 后端、前端开发等多种技术岗位
- 💻 **在线代码编辑器**：内置 Monaco Editor，支持 Go / PHP / JavaScript / Python 等主流语言
- ⚡ **实时代码评测**：提交代码后即时运行并展示测试结果
- 📊 **多维度评估报告**：技术能力、编码能力、系统设计、沟通表达四维雷达图，直观展示面试表现
- 🎭 **面试官风格可选**：友好型、严肃型、压力型三种风格，模拟不同面试场景
- 🔗 **WebSocket 实时通信**：面试过程全程实时交互，低延迟体验
- 🔐 **用户认证体系**：JWT 令牌认证，保障用户数据安全

---

## 技术栈

### 后端（Go）

| 技术 | 说明 |
|------|------|
| Go 1.22 | 主开发语言 |
| Gin | 高性能 Web 框架 |
| GORM + SQLite | ORM 框架 & 轻量级数据库 |
| gorilla/websocket | WebSocket 实时通信 |
| JWT (golang-jwt) | 用户认证与授权 |
| bcrypt | 密码加密存储 |

### 前端（React）

| 技术 | 说明 |
|------|------|
| React 18 + TypeScript | UI 框架 |
| Tailwind CSS 4 | 原子化 CSS 样式方案 |
| Monaco Editor | 代码编辑器（VS Code 同款内核） |
| Chart.js | 雷达图可视化 |
| Vite | 前端构建工具 |

---

## 快速开始

### 方式一：直接运行

**前提条件：** 已安装 Go 1.22+、Node.js 18+、CGO 环境（gcc）

```bash
# 1. 克隆项目
git clone <仓库地址>
cd interview-pilot

# 2. 启动后端服务
export PATH=/usr/lib/go-1.22/bin:$PATH
export CGO_ENABLED=1
go run ./cmd/server/

# 3. 启动前端开发服务器（新开一个终端）
cd web
npm install
npm run dev
```

启动后访问 http://localhost:3000 即可使用。

### 方式二：Docker 部署（推荐）

**前提条件：** 已安装 Docker 和 Docker Compose

```bash
# 克隆项目
git clone <仓库地址>
cd interview-pilot

# 一键构建并启动
docker-compose up --build
```

启动后访问 http://localhost:8080 即可使用。

---

## 项目目录结构

```
interview-pilot/
├── cmd/server/              # 程序入口（main.go）
├── internal/
│   ├── config/              # 配置管理（环境变量读取）
│   ├── handler/             # HTTP 请求处理器 & WebSocket 处理器
│   ├── service/             # 业务逻辑层（用户、面试、题目、报告、AI、代码运行）
│   ├── model/               # 数据模型定义（GORM 模型）
│   ├── middleware/           # 中间件（JWT 认证、CORS 跨域）
│   └── pkg/
│       └── response/        # 统一响应格式封装
├── web/                     # React 前端项目
│   └── src/
│       ├── api.ts           # API 接口调用
│       ├── router.tsx       # 路由配置
│       ├── components/      # 可复用组件
│       └── pages/           # 页面组件
├── data/                    # SQLite 数据库文件存储目录
├── Dockerfile               # 多阶段 Docker 构建文件
├── docker-compose.yml       # Docker Compose 编排配置
└── go.mod                   # Go 模块依赖管理
```

---

## 环境变量配置说明

| 变量名 | 说明 | 默认值 |
|--------|------|--------|
| `SERVER_PORT` | 后端服务监听端口 | `8080` |
| `SERVER_MODE` | 运行模式（`debug` / `release`） | `debug` |
| `JWT_SECRET` | JWT 令牌签名密钥 | `interview-pilot-secret-key-2026` |
| `JWT_EXPIRE` | JWT 令牌有效期（单位：小时） | `168`（7天） |
| `DB_DSN` | SQLite 数据库文件路径 | `./data/interview.db` |
| `AI_API_KEY` | AI 大模型 API 密钥 | （空） |
| `AI_BASE_URL` | AI API 接口地址 | `https://api.openai.com/v1` |
| `AI_MODEL` | 使用的 AI 模型名称 | `gpt-3.5-turbo` |

> 提示：如果不配置 `AI_API_KEY`，系统仍可正常运行，但 AI 面试官将无法进行智能对话。建议参考下方「免费 AI API 配置指南」进行配置。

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
| GET | `/api/v1/interviews` | 获取面试列表（分页） |
| GET | `/api/v1/interviews/:id` | 获取面试详情（含聊天记录） |
| GET | `/api/v1/interviews/:id/report` | 获取面试评估报告 |

### 题目接口（需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/questions` | 获取题目列表（支持按岗位、难度、类型筛选） |

### 代码执行接口（需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/code/execute` | 提交代码并执行 |

### WebSocket 接口（需认证）

| 方法 | 路径 | 说明 |
|------|------|------|
| WS | `/ws/interview/:id` | 面试实时通信（通过 URL 参数 `token` 传递 JWT） |

### 健康检查

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/health` | 服务健康状态检查 |

---

## 免费 AI API 配置指南

本系统兼容 OpenAI API 格式，推荐使用以下免费方案：

### 推荐方案：智谱 AI GLM-4-Flash（永久免费）

[智谱 AI](https://open.bigmodel.cn/) 提供的 GLM-4-Flash 模型永久免费，完全兼容 OpenAI API 格式。

**配置步骤：**

1. 前往 [智谱 AI 开放平台](https://open.bigmodel.cn/) 注册账号
2. 在控制台中创建 API 密钥
3. 设置以下环境变量：

```bash
export AI_API_KEY="你的智谱AI API密钥"
export AI_BASE_URL="https://open.bigmodel.cn/api/paas/v4"
export AI_MODEL="glm-4-flash"
```

4. 重启服务即可生效

### 其他可选方案

| 提供商 | 免费模型 | API 地址格式 |
|--------|----------|-------------|
| 智谱 AI | GLM-4-Flash | `https://open.bigmodel.cn/api/paas/v4` |
| DeepSeek | DeepSeek-Chat | `https://api.deepseek.com/v1` |
| 阿里云百炼 | Qwen-Turbo | `https://dashscope.aliyuncs.com/compatible-mode/v1` |

> 以上方案均兼容 OpenAI API 格式，只需修改 `AI_API_KEY`、`AI_BASE_URL`、`AI_MODEL` 三个环境变量即可切换。

---

## 参赛信息

本项目为 **TRAE x 脉脉「AI无限职场」SOLO 挑战赛** 参赛作品。

---

## License

[MIT](./LICENSE)
