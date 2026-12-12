# Gin + Goroutine + slog + GORM Demo

项目使用 Gin 提供 HTTP 接口，Wire 注入依赖，`go func()` 执行后台任务，
`log/slog` 输出 JSON 日志，GORM 连接 SQLite 并保存任务结果。

## 运行

```bash
go mod download
go run ./cmd/server
```

默认监听 `:8081`，连接当前目录的 `demo.db`，启动时自动创建 `demo_tasks` 表。
SQLite 驱动需要启用 CGO（`CGO_ENABLED=1`）及 C 编译器，macOS 可使用 Xcode Command Line Tools。

可通过环境变量配置：

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `SERVER_ADDR` | `:8081` | HTTP 监听地址 |
| `DATABASE_DSN` | `demo.db` | SQLite 文件路径或 `:memory:` |
| `LOG_LEVEL` | `INFO` | `DEBUG`、`INFO`、`WARN`、`ERROR`；DEBUG 包含 SQL 日志 |

```bash
LOG_LEVEL=DEBUG DATABASE_DSN=demo.db SERVER_ADDR=:8081 go run ./cmd/server
```

`configs/config.yaml` 是原有示例配置，当前入口使用上述环境变量。

## 异步任务与数据库示例

提交任务：

```bash
curl -X POST http://localhost:8081/api/v1/demo/tasks \
  -H 'Content-Type: application/json' \
  -d '{"message":"hello gorm"}'
```

接口先使用 GORM 保存 `pending` 状态，随后通过 `go func(id uint, message string)`
启动后台任务，并立即返回 HTTP 202 和任务 ID。任务模拟耗时操作，将消息转成大写，
再更新数据库中的 `status` 为 `completed`、`result` 为 `HELLO GORM`。

使用返回的 ID 查询任务，例如 ID 为 1：

```bash
curl http://localhost:8081/api/v1/demo/tasks/1
```

完成后的响应示例（省略时间字段）：

```json
{
  "message": "success",
  "data": {
    "id": 1,
    "message": "hello gorm",
    "status": "completed",
    "result": "HELLO GORM"
  }
}
```

后台任务使用独立超时 context，HTTP 请求结束后继续执行；不在 goroutine 中使用
`gin.Context`。最多同时执行 16 个任务，超出时返回 HTTP 503。
收到 Ctrl+C 或 SIGTERM 后停止接收请求，等待后台任务完成，再关闭数据库。
这是进程内 goroutine 示例，强制终止进程后不会自动重试未完成的任务。

日志包含 HTTP 请求、数据库连接、任务开始和完成事件；原有线程池日志也接入 `slog`。

## 原有接口

- `GET /api/v1/hello`
- `GET /api/v1/worker/info`
- `POST /api/v1/worker/task`
- `POST /api/v1/snowflake/start`
- `POST /api/v1/snowflake/logging/start`
- `GET /api/v1/snowflake/status`
- `POST /api/v1/snowflake/stop`
- `POST /api/v1/snowflake/task`

## 代码位置与验证

- `cmd/server/main.go`：slog 初始化、Gin 路由、服务启动和退出。
- `internal/database/database.go`：GORM 连接、连接池、自动建表及 SQL 日志。
- `internal/model/demo_task.go`：数据库模型。
- `internal/service/demo.go`：`go func()` 后台任务及 GORM 读写。
- `internal/handler/demo.go`：提交和查询接口。

```bash
go test -race ./...
go vet ./...
```

修改 Wire providers 后重新生成依赖注入代码：

```bash
go generate ./cmd/server
```
