# QQ Video Editor (MVP)

基于纯 Go 的 AI 智剪适配版 MVP，实现了：

- QQ 账号绑定（验证码流程）
- 群聊仅 @ 触发、首次交互合规须知
- `<=200MB` 直传 / `>200MB` 分片上传引导
- 异步剪辑任务队列与结果回传策略（直发或下载链接+提取码）
- 7 天数据保留清理循环（内存版演示）

## 环境要求

- Go `>=1.22`
- `curl`
- `python3`（仅用于本地联调脚本解析 JSON）

## 启动服务

```bash
go run ./cmd/server
```

默认监听 `:8080`。

## 一键本地联调（推荐）

项目提供脚本会自动完成：

1. 启动服务并检查 `/health`
2. 模拟 QQ 私聊发送 `绑定账号`
3. 请求并校验验证码完成绑定
4. 上传 `<=200MB` 素材并创建任务
5. 轮询任务完成状态
6. 上传 `>200MB` 素材验证分片上传引导

执行：

```bash
./scripts/e2e_local.sh
```

可选参数：

```bash
BASE_URL=http://127.0.0.1:8080 QQ_ID=10001 ./scripts/e2e_local.sh
```

## 手动联调关键接口

- `POST /qq/message`：机器人消息入口（私聊/群聊@）
- `POST /auth/bind/request`：请求验证码
- `POST /auth/bind/verify`：验证码校验绑定
- `POST /materials/intake`：素材接收与大小分流
- `POST /tasks`：创建剪辑任务
- `GET /tasks/:id`：查询任务状态
