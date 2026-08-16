# 部署与运行

## 本地构建与测试

要求 Go 1.21+（实际验证环境为 go1.26.5，GOTOOLCHAIN=local）。

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 运行服务

```bash
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `PORT` 修改。

## Docker 部署

仓库已包含以下文件：

- `Dockerfile`
- `benzhi.Dockerfile`（与 Dockerfile 逐字一致）
- `.dockerignore`
- `build_docker.sh`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`

### 构建镜像

```bash
./build_docker.sh
# 或
./build_benzhi_docker.sh
```

脚本支持多架构构建（linux/amd64、linux/arm64），生成后可直接推送或本地加载。

### 运行容器

```bash
docker run -p 8080:8080 <镜像名>
```

容器内服务监听 8080，无需外部依赖，可离线运行。

### 离线验收

构建完成后，可在无网络环境下加载镜像并运行，验证服务可正常响应 HTTP 请求。
