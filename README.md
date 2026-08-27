# Heritage Field Briefing

该服务帮助遗产现场团队建立地点简报、登记证据，并在准备条件满足时发布行动通报。现场协调人负责工作窗口，研究员补充证据，审阅人确认发布。

## 目录

- `cmd/fieldbrief`：HTTP 服务入口。
- `internal/api`：路由、请求解析和 JSON 响应。
- `internal/briefing`：简报生命周期、准备度与工作窗口规则。
- `internal/evidence`：证据条目的校验、汇总和质量判断。
- `internal/bulletin`：行动通报生成、受众与发布历史。

## 运行

```bash
go run ./cmd/fieldbrief
```

服务默认监听 `127.0.0.1:18090`。可通过 `FIELD_BRIEF_ADDR` 覆盖监听地址。

## 验证

```bash
go build ./...
go test ./...
curl http://127.0.0.1:18090/healthz
```

主要接口包括 `POST /briefings`、`POST /briefings/{id}/evidence` 与 `POST /briefings/{id}/publish`。

