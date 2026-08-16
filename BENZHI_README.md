# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0016`
- 项目名称：纺织染缸色批复核服务
- 项目说明：纺织染缸色批复核服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0016:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0016:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0016:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 纺织染缸色批复核服务

本服务是一个基于 Go 标准库的 HTTP JSON API 应用，用于管理纺织染缸、色批、色差测量以及复核流程。项目采用内存存储，无外部依赖，适合演示、测试和容器化部署。

## 功能概览

- 染缸登记
- 色批登记
- 录入多次色差测量（标准值、实测值、容差）
- 完成测量，将批次置为待复核
- 提交复核，进入待复核队列
- 批准放行（超差批次禁止放行）
- 退回返工（旧测量保留但不参与新轮次判定）
- 查询所有待复核批次

## 目录结构

```
.
├── cmd/server/main.go          # 服务入口
├── internal/domain/            # 领域模型、状态、错误
├── internal/repository/        # 内存存储实现
├── internal/service/           # 业务逻辑层
├── internal/httpapi/           # HTTP API 层
├── docs/                       # 中文接口说明、部署与示例
├── go.mod
├── README.md
└── ... (固定环境文件)
```

## 快速开始

### 本地运行

```bash
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `PORT` 修改。

### 运行测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## API 说明

详细接口文档见 [docs/api.md](docs/api.md)。

## 部署

项目已包含 Docker 相关文件：`Dockerfile`、`benzhi.Dockerfile`、`.dockerignore`、`build_docker.sh`、`build_benzhi_docker.sh` 以及 `BENZHI_README.md`。这些文件已随仓库提供，可直接用于构建双架构镜像（linux/amd64、linux/arm64）。

### Docker 构建示例

```bash
./build_docker.sh
# 或
./build_benzhi_docker.sh
```

构建完成后可离线运行容器，默认监听 8080 端口。详细说明见 [docs/deploy.md](docs/deploy.md)。

## 使用示例

请参考 [docs/usage.md](docs/usage.md) 获取完整的 curl 命令示例。

## 许可证

本示例项目仅供学习与测试使用。
