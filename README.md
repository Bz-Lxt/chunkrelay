# chunkrelay

本机持久化的分块中继服务。分片落盘到 `parts/`，拼合后的对象落到 `objects/`，
状态记在 SQLite（开启原生 WAL），应用层另写一份预写日志保证进程被杀死后仍能重放恢复。
时钟默认 Asia/Shanghai。

`docker compose up -d --build` 后访问 http://127.0.0.1:18125/ 。

## 接口

- `POST /v1/uploads`  JSON `{name,size}` 开启会话
- `POST /v1/parts?id=会话ID&index=序号`  body 为分片字节
- `POST /v1/complete?id=会话ID`  拼合并校验，返回内容寻址对象
- `GET /v1/objects/<摘要>`  读取拼合后对象
- `DELETE /v1/uploads?id=会话ID`  放弃未完成会话
- `GET /health`  健康探针
- `GET /`  运维页
