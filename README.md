# 校准活动编排服务

校准活动编排服务帮助科研设施运维团队登记实验仪器、采集校准读数、完成复核，并为每次活动保留可追溯的事件时间线。

## 目录
- `cmd/calibration-server`：HTTP 服务入口。
- `internal/model`：仪器、活动、测量、复核和事件领域模型。
- `internal/catalog`：仪器校准类别、通道与阈值配置。
- `internal/store`：并发安全的内存存储。
- `internal/service`：状态机、校验和报告业务逻辑。
- `internal/api`：JSON HTTP 接口与错误响应。

## 运行
```bash
go run ./cmd/calibration-server
go test ./...
go build ./...
```
默认监听 `127.0.0.1:8086`；可用 `CALIBRATION_ADDR` 修改地址。

## API
- `GET /health` 返回服务状态。
- `POST /v1/instruments` 登记仪器，`GET /v1/instruments` 查询仪器。
- `POST /v1/campaigns` 发起校准活动，`GET /v1/campaigns/{id}` 查询活动。
- `POST /v1/campaigns/{id}/measurements` 记录通道测量值。
- `POST /v1/campaigns/{id}/review` 提交复核结论。
- `GET /v1/reports/campaigns/{id}` 读取带事件时间线的报告。
