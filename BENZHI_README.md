# heritage-field-briefing-7610 Docker 交付说明

基于 Go 实现的遗产现场简报 Web 服务，一款后端服务，处理遗产地点简报建立、证据归集与行动通报发布。

## 项目概览
- 该服务帮助遗产现场团队建立地点简报、登记证据，并在准备条件满足时发布行动通报。现场协调人负责工作窗口，研究员补充证据，审阅人确认发布。
- Go module: `heritage-field-briefing`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/fieldbrief
```

## Docker 构建

```bash
./build_benzhi_docker.sh heritage-field-briefing-7610-benzhi linux/amd64
docker run --rm -it heritage-field-briefing-7610-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `80`, `82`, `88`, `18090`
