# 第一阶段：构建 Go 后端
FROM golang:1.22-alpine AS backend-builder
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o server ./cmd/server/

# 第二阶段：构建 React 前端
FROM node:22-alpine AS frontend-builder
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# 第三阶段：运行时镜像
FROM alpine:3.19
# 安装代码执行所需的运行时环境
RUN apk add --no-cache ca-certificates php-cli nodejs python3 go
WORKDIR /app
COPY --from=backend-builder /app/server .
COPY --from=frontend-builder /app/web/dist ./web/dist
COPY data ./data
EXPOSE 8080
ENV SERVER_PORT=8080
ENV SERVER_MODE=release
ENV DB_DSN=./data/interview.db
CMD ["./server"]
