# GitHub 仓库上传指南

---

## 1. 在 GitHub 创建仓库

1. 登录 https://github.com
2. 点击右上角 **"+"** -> **"New repository"**
3. 填写仓库信息：
   - **Repository name**: `interview-pilot`
   - **Description**: `AI面试官模拟系统 | TRAE × 脉脉「AI无限职场」SOLO挑战赛参赛作品`
   - 选择 **Public**（公开）
   - **不要**勾选 "Add a README file"
   - **不要**勾选 "Add .gitignore"
4. 点击 **"Create repository"**

---

## 2. 初始化本地 Git 仓库

```bash
cd ~/interview-pilot

# 初始化 Git
git init

# 添加所有文件
git add .

# 首次提交
git commit -m "feat: InterviewPilot AI面试官模拟系统初始版本

- Go后端：Gin框架 + GORM + WebSocket + JWT认证
- React前端：TypeScript + Tailwind CSS + Monaco Editor + Chart.js
- AI面试官：智能追问引擎 + 多维度评分
- 代码沙箱：支持Go/PHP/JS/Python实时执行
- 面试报告：雷达图 + 分项评分 + 改进建议
- 题库：10+道Go/PHP/JS面试题"

# 关联远程仓库（替换 YOUR_USERNAME）
git remote add origin https://github.com/YOUR_USERNAME/interview-pilot.git

# 推送到 GitHub
git branch -M main
git push -u origin main
```

> **注意**：请将 `YOUR_USERNAME` 替换为你的 GitHub 用户名。

---

## 3. .gitignore 文件内容

项目根目录应该有以下 `.gitignore` 文件：

```gitignore
# Go
bin/
*.exe
*.exe~
*.dll
*.so
*.dylib
*.test
*.out
vendor/

# 数据库
data/*.db
data/*.db-journal
data/*.db-wal

# 前端
web/node_modules/
web/dist/

# IDE
.idea/
.vscode/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# 环境变量
.env
.env.local
```

如果项目中还没有 `.gitignore` 文件，请先创建该文件再执行 `git add .`。

---

## 4. 验证

推送成功后，访问以下地址应该能看到完整项目代码：

```
https://github.com/YOUR_USERNAME/interview-pilot
```

请确认以下内容均已正确上传：

- `cmd/` - Go 入口
- `internal/` - 后端业务代码
- `web/` - 前端源码（`node_modules/` 和 `dist/` 已忽略）
- `go.mod` / `go.sum` - Go 依赖
- `Dockerfile` / `docker-compose.yml` - Docker 配置
- `docs/` - 文档目录
- `.gitignore` - Git 忽略规则
