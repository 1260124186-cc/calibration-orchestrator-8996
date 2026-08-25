# calibration-orchestrator__004 Docker 交付说明

基于 Go 实现的科研设施校准 API 服务，一款后端服务，处理实验仪器登记、校准活动采样、多通道评估和复核报告。

## 项目概览
- 校准活动编排服务帮助科研设施运维团队登记实验仪器、采集校准读数、完成复核，并为每次活动保留可追溯的事件时间线。
- Go module: `example.com/calibration-orchestrator`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/calibration-server
```

## Docker 构建

```bash
./build_benzhi_docker.sh calibration-orchestrator__004-benzhi linux/amd64
docker run --rm -it calibration-orchestrator__004-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `8086`
