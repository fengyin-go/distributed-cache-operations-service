# 缓存服务 (Cache Service)

纯 Go 标准库实现的缓存运维 HTTP API，零第三方依赖。

## 运行

```bash
cd origin
go run ./cmd/server
```

默认监听 `:8080`，业务接口统一位于 `/api/` 路径。

## API 列表

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/namespaces | 创建命名空间 |
| GET | /api/namespaces | 命名空间列表 |
| GET | /api/namespaces/{id} | 获取命名空间 |
| PUT | /api/namespaces/{id} | 更新命名空间 |
| DELETE | /api/namespaces/{id} | 删除命名空间 |
| POST | /api/namespaces/{id}/flush | 清空命名空间缓存 |
| POST | /api/cache-entries | 设置缓存条目 |
| GET | /api/cache-entries | 缓存条目列表 |
| GET | /api/cache-entries/lookup | 查询缓存条目（get） |
| DELETE | /api/cache-entries/lookup | 删除缓存条目 |
| POST | /api/eviction-policies | 创建淘汰策略 |
| GET | /api/eviction-policies | 淘汰策略列表 |
| GET | /api/eviction-policies/{id} | 获取淘汰策略 |
| PUT | /api/eviction-policies/{id} | 更新淘汰策略 |
| DELETE | /api/eviction-policies/{id} | 删除淘汰策略 |
| POST | /api/cache-nodes | 创建缓存节点 |
| GET | /api/cache-nodes | 缓存节点列表 |
| GET | /api/cache-nodes/{id} | 获取缓存节点 |
| PUT | /api/cache-nodes/{id} | 更新缓存节点 |
| DELETE | /api/cache-nodes/{id} | 删除缓存节点 |
| POST | /api/cache-nodes/{id}/heartbeat | 节点心跳 |
| POST | /api/cache-nodes/health-check | 健康检查 |
| POST | /api/hit-stats | 创建命中统计 |
| GET | /api/hit-stats | 命中统计列表 |
| GET | /api/hit-stats/{id} | 获取命中统计 |
| GET | /api/hit-stats/summary | 命中率汇总 |
| DELETE | /api/hit-stats/{id} | 删除命中统计 |
| POST | /api/invalidation-logs | 创建失效记录 |
| GET | /api/invalidation-logs | 失效记录列表 |
| GET | /api/invalidation-logs/{id} | 获取失效记录 |
| DELETE | /api/invalidation-logs/{id} | 删除失效记录 |
| POST | /api/audit-logs | 创建审计日志 |
| GET | /api/audit-logs | 审计日志列表 |
| GET | /api/audit-logs/{id} | 获取审计日志 |
| DELETE | /api/audit-logs/{id} | 删除审计日志 |
| GET | /api/export/summary | 数据导出汇总 |

所有 API 需要 Header `X-API-Key: cache-secret-key` 或在 URL 传 `?api_key=cache-secret-key`。
