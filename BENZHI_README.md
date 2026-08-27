基于 Go 实现的分布式缓存运维 API 服务，提供缓存条目、命名空间、节点分片、预热、备份和状态监测能力。

# distributed-cache-operations-service__024

## 构建镜像

请从**仓库根目录**执行；`benzhi.Dockerfile`、`build_benzhi_docker.sh`、`BENZHI_README.md` 均固定在该目录：

```bash
./build_benzhi_docker.sh <image-name> [linux/amd64|linux/arm64]
```

## 标准命令

```bash
go build ./...     # 编译
go run ./cmd/app   # 启动（如项目可运行）
go test ./...      # 测试（如有）
```

## 环境

- 基础镜像: golang:1.26
- Go 模块目录: `.`
- 依赖已在镜像构建阶段预下载，容器内离线可用。
- 容器内工作目录: `/app`
