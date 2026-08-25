基于 Go 实现的智能电梯群控调度系统项目，一款楼宇设备控制服务，完成呼梯登记、多轿厢任务分配、派梯、防撞互锁与困人救援联动。

## 项目简介

ElevatorGroupControl 是一个自包含的楼宇电梯群控调度服务。写字楼内的多台轿厢组成一个群控组，
服务接收厅外呼梯、按距离与方向评分分派轿厢、维护轿厢停靠计划，并通过井道防撞互锁与困人救援
联动保证运行安全。系统附带 Web 控制台页面，可查看呼梯队列、轿厢状态与运行事件。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/elevator -addr 127.0.0.1:8090 -floors 20 -cabins 4 -capacity 8
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /` 控制台页面
- `GET /api/v1/calls` 呼梯队列
- `GET /api/v1/cabins` 轿厢实时与缓存状态
- `POST /api/v1/dispatch` 登记并派梯（floor、dir 参数）
- `POST /api/v1/rescue` 困人救援动作（cabin、action 参数：alarm/start/complete）
- `GET /api/v1/stats` 运行统计
- `GET /api/v1/events` 最近运行事件

## 容器内验证

```bash
go test -mod=vendor ./...
go build -mod=vendor ./...
go vet -mod=vendor ./...
```
