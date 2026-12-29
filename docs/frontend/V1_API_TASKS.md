# 任务主流程

> Revision: V8 current contract (2026-07-20)
> Source: docs/api/openapi.yaml

> 来源: `docs/api/openapi.yaml`；业务口径参考 V1 四份权威文档。本文不覆盖 OpenAPI 契约。

任务创建、列表、详情、模块动作、分派、取消、归档与工作流操作。

## Family 约定

- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 本文件覆盖 `219` 个 `/v1` path；同一路径多 method 合并在同一节。

## POST /v1/integration/asset-media/workers/claim

### 简介
支持方法: POST。

- `POST`: Claim NAS jobs with fenced leases

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `worker_id` | string | 是 | - |
| `limit` | integer | 否 | - |
| `class` | enum(render/transfer) | 否 | Reserve one renderer slot separately from two transfer slots. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "job": "...",
      "source": "...",
      "checkpoint": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<AssetMediaWorkerClaim> | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid credential |
| 403 | 见 `error.code` | 见 `deny_code` | Resource permission denied |
| 404 | 见 `error.code` | 见 `deny_code` | Not found |
| 409 | 见 `error.code` | 见 `deny_code` | Lease or source version conflict; ZIP failures include explicit available_items |
| 410 | 见 `error.code` | 见 `deny_code` | Source disabled or missing |
| 503 | 见 `error.code` | 见 `deny_code` | Service temporarily unavailable |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/asset-media/workers/claim \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/asset-media/workers/heartbeat

### 简介
支持方法: POST。

- `POST`: Renew NAS lease and report actual phase progress

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `job_id` | string | 是 | - |
| `worker_id` | string | 是 | - |
| `lease_epoch` | integer | 是 | - |
| `phase` | string | 否 | - |
| `processed_bytes` | integer | 否 | - |
| `total_bytes` | integer | 否 | - |
| `error_code` | string | 否 | - |
| `retryable` | boolean | 否 | - |
| `result` | ExternalMediaResult | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "accepted": true
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetMediaAccepted | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid credential |
| 403 | 见 `error.code` | 见 `deny_code` | Resource permission denied |
| 404 | 见 `error.code` | 见 `deny_code` | Not found |
| 409 | 见 `error.code` | 见 `deny_code` | Lease or source version conflict; ZIP failures include explicit available_items |
| 410 | 见 `error.code` | 见 `deny_code` | Source disabled or missing |
| 503 | 见 `error.code` | 见 `deny_code` | Service temporarily unavailable |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/asset-media/workers/heartbeat \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/asset-media/workers/uploads

### 简介
支持方法: POST。

- `POST`: Obtain or resume scoped multipart upload authorization

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | AssetMediaUploadRequest | 视接口 | OpenAPI 声明的整体对象。 |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "checkpoint": {
      "object_key": "...",
      "upload_id": "...",
      "part_size": "...",
      "size": "...",
      "mime_type": "...",
      "sha256": "..."
    }
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetMediaUploadResponse | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid credential |
| 403 | 见 `error.code` | 见 `deny_code` | Resource permission denied |
| 404 | 见 `error.code` | 见 `deny_code` | Not found |
| 409 | 见 `error.code` | 见 `deny_code` | Lease or source version conflict; ZIP failures include explicit available_items |
| 410 | 见 `error.code` | 见 `deny_code` | Source disabled or missing |
| 503 | 见 `error.code` | 见 `deny_code` | Service temporarily unavailable |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/asset-media/workers/uploads \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/asset-media/workers/complete

### 简介
支持方法: POST。

- `POST`: Commit a version-checked NAS result or failure

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `job_id` | string | 是 | - |
| `worker_id` | string | 是 | - |
| `lease_epoch` | integer | 是 | - |
| `phase` | string | 否 | - |
| `processed_bytes` | integer | 否 | - |
| `total_bytes` | integer | 否 | - |
| `error_code` | string | 否 | - |
| `retryable` | boolean | 否 | - |
| `result` | ExternalMediaResult | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "accepted": true
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetMediaAccepted | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid credential |
| 403 | 见 `error.code` | 见 `deny_code` | Resource permission denied |
| 404 | 见 `error.code` | 见 `deny_code` | Not found |
| 409 | 见 `error.code` | 见 `deny_code` | Lease or source version conflict; ZIP failures include explicit available_items |
| 410 | 见 `error.code` | 见 `deny_code` | Source disabled or missing |
| 503 | 见 `error.code` | 见 `deny_code` | Service temporarily unavailable |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/asset-media/workers/complete \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/asset-media/validate-ticket

### 简介
支持方法: POST。

- `POST`: Reauthorize a signed gateway ticket against current user and source state

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `ticket` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "source": "nas",
    "content_id": "string",
    "source_version": "string",
    "filename": "string",
    "mime_type": "string",
    "size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetMediaReadTarget | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid identity |
| 403 | 见 `error.code` | 见 `deny_code` | Current permission or resource scope denied |
| 404 | 见 `error.code` | 见 `deny_code` | Resource or owned request not found |
| 409 | 见 `error.code` | 见 `deny_code` | Source version changed or operation conflicts with current state |
| 410 | 见 `error.code` | 见 `deny_code` | Source disabled or source file unavailable |
| 503 | 见 `error.code` | 见 `deny_code` | Media capability temporarily unavailable |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/asset-media/validate-ticket \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/external-assets/scans/start

### 简介
支持方法: POST。

- `POST`: Register a complete NAS scan

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `scan_id` | string | 是 | - |
| `agent_id` | string | 是 | - |
| `agent_epoch` | string | 是 | - |
| `root_identity` | string | 是 | - |
| `origin_root` | enum(/p3) | 是 | - |
| `start_sequence` | integer | 是 | - |
| `end_sequence` | integer | 是 | - |
| `shard_index` | integer | 是 | - |
| `shard_count` | enum(2) | 是 | - |
| `parts` | integer | 是 | - |
| `files` | integer | 是 | - |
| `manifest_sha256` | string | 是 | - |
| `read_errors` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "scan_id": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetMediaScanResponse | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid identity |
| 403 | 见 `error.code` | 见 `deny_code` | Current permission or resource scope denied |
| 404 | 见 `error.code` | 见 `deny_code` | Resource or owned request not found |
| 409 | 见 `error.code` | 见 `deny_code` | Source version changed or operation conflicts with current state |
| 410 | 见 `error.code` | 见 `deny_code` | Source disabled or source file unavailable |
| 503 | 见 `error.code` | 见 `deny_code` | Media capability temporarily unavailable |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/external-assets/scans/start \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/external-assets/scans/parts

### 简介
支持方法: POST。

- `POST`: Store immutable part of a complete NAS scan

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `scan_id` | string | 是 | - |
| `part` | integer | 是 | - |
| `sha256` | string | 是 | - |
| `items` | array<ExternalAssetFilesystemEvent> | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "scan_id": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetMediaScanResponse | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid identity |
| 403 | 见 `error.code` | 见 `deny_code` | Current permission or resource scope denied |
| 404 | 见 `error.code` | 见 `deny_code` | Resource or owned request not found |
| 409 | 见 `error.code` | 见 `deny_code` | Source version changed or operation conflicts with current state |
| 410 | 见 `error.code` | 见 `deny_code` | Source disabled or source file unavailable |
| 503 | 见 `error.code` | 见 `deny_code` | Media capability temporarily unavailable |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/external-assets/scans/parts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/external-assets/scans/complete

### 简介
支持方法: POST。

- `POST`: Validate and queue a complete NAS scan

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `scan_id` | string | 是 | - |
| `agent_id` | string | 是 | - |
| `agent_epoch` | string | 是 | - |
| `root_identity` | string | 是 | - |
| `origin_root` | enum(/p3) | 是 | - |
| `start_sequence` | integer | 是 | - |
| `end_sequence` | integer | 是 | - |
| `shard_index` | integer | 是 | - |
| `shard_count` | enum(2) | 是 | - |
| `parts` | integer | 是 | - |
| `files` | integer | 是 | - |
| `manifest_sha256` | string | 是 | - |
| `read_errors` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "scan_id": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetMediaScanResponse | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid identity |
| 403 | 见 `error.code` | 见 `deny_code` | Current permission or resource scope denied |
| 404 | 见 `error.code` | 见 `deny_code` | Resource or owned request not found |
| 409 | 见 `error.code` | 见 `deny_code` | Source version changed or operation conflicts with current state |
| 410 | 见 `error.code` | 见 `deny_code` | Source disabled or source file unavailable |
| 503 | 见 `error.code` | 见 `deny_code` | Media capability temporarily unavailable |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/external-assets/scans/complete \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/access/permissions

### 简介
支持方法: GET。

- `GET`: List the code-maintained capability catalog

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "code": "...",
      "module": "...",
      "name": "...",
      "description": "...",
      "risk_level": "...",
      "enabled": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<AccessPermission> | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/access/permissions \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/access/roles

### 简介
支持方法: GET, POST。

- `GET`: List administrator-managed business roles
- `POST`: Create a business role

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `include_archived` | query | boolean | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "code": "...",
      "name": "...",
      "description": "...",
      "system_protected": "...",
      "version": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<AccessRole> | 是 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/access/roles \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `code` | string | 是 | - |
| `name` | string | 是 | - |
| `description` | string | 否 | - |
| `permissions` | array<AccessRolePermission> | 否 | - |
| `reason` | string | 是 | - |
| `expected_policy_revision` | integer | 是 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "policy_revision": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AccessPolicyMutationResult | 是 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/access/roles \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/access/roles/{id}

### 简介
支持方法: PATCH。

- `PATCH`: Update role display metadata

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `name` | string | 是 | - |
| `description` | string | 否 | - |
| `expected_version` | integer | 是 | - |
| `reason` | string | 是 | - |
| `expected_policy_revision` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "policy_revision": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AccessPolicyMutationResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/access/roles/<id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/access/roles/{id}/archive

### 简介
支持方法: POST。

- `POST`: Archive an in-use role without physical deletion

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `expected_version` | integer | 是 | - |
| `reason` | string | 是 | - |
| `expected_policy_revision` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "policy_revision": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AccessPolicyMutationResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/access/roles/<id>/archive \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PUT /v1/access/roles/{id}/permissions

### 简介
支持方法: PUT。

- `PUT`: Atomically replace a role's capability set

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PUT` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `permissions` | array<AccessRolePermission> | 是 | - |
| `expected_role_version` | integer | 是 | - |
| `reason` | string | 是 | - |
| `expected_policy_revision` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "policy_revision": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AccessPolicyMutationResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X PUT https://api.example.com/v1/access/roles/<id>/permissions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/access/users

### 简介
支持方法: GET。

- `GET`: Returns only stable user and organization identifiers plus display labels. The route is governed by `access_policy.view` or `access_policy.manage` and never by legacy administrator roles.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | Matches username or display name. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "username": "...",
      "display_name": "...",
      "department": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<AccessPolicyUserOption> | 是 | - |
| `pagination` | PaginationMeta | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/access/users \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PUT /v1/access/users/{id}/assignments

### 简介
支持方法: PUT。

- `PUT`: Atomically replace a user's roles and stable organization-ID scopes

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PUT` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `expected_policy_revision` | integer | 是 | - |
| `reason` | string | 是 | - |
| `assignments` | array<AccessAssignment> | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "policy_revision": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AccessPolicyMutationResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X PUT https://api.example.com/v1/access/users/<id>/assignments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/access/users/{id}/effective

### 简介
支持方法: GET。

- `GET`: Resolve capabilities, scopes, sources and policy revision

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "user_id": 123,
    "policy_revision": 123,
    "permissions": [
      "..."
    ],
    "assignments": [
      "..."
    ],
    "sources": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | EffectiveAccess | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/access/users/<id>/effective \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/access/org-policies/{subject_type}/{subject_id}

### 简介
支持方法: GET, PUT。

- `GET`: Read explicitly enabled defaults for an organization ID
- `PUT`: Atomically replace policies for an organization ID

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `PUT` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `subject_type` | path | enum(department/team) | 是 | - |
| `subject_id` | path | integer | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "subject_type": "...",
      "subject_id": "...",
      "role_id": "...",
      "scope_mode": "...",
      "enabled": "...",
      "version": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<AccessOrgPolicy> | 是 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/access/org-policies/<subject_type>/<subject_id> \
  -H "Authorization: Bearer $TOKEN"
```

#### PUT 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `subject_type` | path | enum(department/team) | 是 | - |
| `subject_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `policies` | array<AccessOrgPolicy> | 是 | - |
| `reason` | string | 是 | - |
| `expected_policy_revision` | integer | 是 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "policy_revision": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AccessPolicyMutationResult | 是 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

##### curl 示例
```bash
curl -X PUT https://api.example.com/v1/access/org-policies/<subject_type>/<subject_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/access/preview

### 简介
支持方法: POST。

- `POST`: Preview the current effective-access projection for a user

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `user_id` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "user_id": 123,
    "policy_revision": 123,
    "permissions": [
      "..."
    ],
    "assignments": [
      "..."
    ],
    "sources": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | EffectiveAccess | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/access/preview \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/access/events

### 简介
支持方法: GET。

- `GET`: List access-policy audit events

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `limit` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "action": "...",
      "actor_id": "...",
      "reason": "...",
      "policy_revision": "...",
      "created_at": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<AccessPolicyEvent> | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/access/events \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/submit-design

### 简介
支持方法: POST。

- `POST`: Ordinary/customization design tasks submit one source per group plus the designer's single/set decision; final outputs are rejected at this stage. Retouch tasks submit final outputs here and complete directly. The caller must be the current task handler (with legacy `designer_id` fallback) and hold `task.upload_source` in the task's stable organization scope. Upload-session completion never advances workflow state.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `expected_workflow_revision` | integer | 是 | - |
| `idempotency_key` | string | 是 | - |
| `groups` | array<SubmitResourceGroupInput> | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "workflow_revision": 123,
    "groups": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ResourceBundle | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/submit-design \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/audit/decision

### 简介
支持方法: POST。

- `POST`: Only the current audit handler may upload audit files, approve or return the task. Claim before editing. Approval uploads a complete final set for every resource group. The auditor may retain or revise each designer-selected single/set mode and may replace the source file; otherwise the designer source remains effective without copying its file bytes. Approval finalizes resources and returns only after the task is `Completed`. Return requires a reason and restores the design stage without accepting a partial final set.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `decision` | enum(approve/return_to_design) | 是 | - |
| `expected_workflow_revision` | integer | 是 | - |
| `idempotency_key` | string | 是 | - |
| `reason` | string | 否 | - |
| `groups` | array<SubmitResourceGroupInput> | 否 | Required and complete for approve; omitted or empty for return_to_design. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "workflow_revision": 123,
    "groups": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ResourceBundle | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/audit/decision \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/audit/handover-candidates

### 简介
支持方法: GET。

- `GET`: List PendingAudit tasks currently handled by the caller and eligible for handover

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `keyword` | query | string | 否 | - |
| `status` | query | enum(PendingAudit) | 否 | - |
| `owner_org_team` | query | string | 否 | Display filter only; authorization uses stable organization IDs. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "pagination": {
      "page": "...",
      "page_size": "...",
      "total": "..."
    },
    "eligible_count": 123,
    "selected_limit": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AuditHandoverCandidateListResponse | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/audit/handover-candidates \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/audit/handover-batch

### 简介
支持方法: POST。

- `POST`: Hand over caller-owned PendingAudit tasks to an eligible auditor

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `mode` | enum(explicit/all_matching) | 是 | - |
| `task_ids` | array<integer> | 否 | Required when `mode=explicit`. |
| `filters` | object | 否 | Candidate filters reused by `mode=all_matching`; the backend recomputes candidates and ignores frontend list state. |
| `to_auditor_id` | integer | 是 | - |
| `reason` | string | 是 | - |
| `current_judgement` | string | 否 | - |
| `risk_remark` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "success_count": 123,
    "failure_count": 123,
    "results": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | BatchAuditHandoverResponse | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/audit/handover-batch \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/audit/ownership

### 简介
支持方法: POST。

- `POST`: The current reviewer may release their task. Scoped administrators with assignment rights can release or reassign with a reason, cancelling any pending handover. Revision conflicts require a refresh.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `action` | enum(release/reassign) | 是 | - |
| `expected_workflow_revision` | integer | 是 | - |
| `to_auditor_id` | integer | 否 | Required only for reassign. |
| `reason` | string | 否 | Required for administrator intervention. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/audit/ownership \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/audit/handover

### 简介
支持方法: POST。

- `POST`: The task row is locked and its current handler and workflow revision are revalidated before any handover record or event is written. The intended recipient must have scoped audit and handover grants.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `to_auditor_id` | integer | 是 | - |
| `reason` | string | 是 | - |
| `current_judgement` | string | 否 | - |
| `risk_remark` | string | 否 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "handover_no": "string",
    "task_id": 123,
    "from_auditor_id": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AuditHandover | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/audit/handover \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/audit/handovers

### 简介
支持方法: GET。

- `GET`: List audit handovers visible in the caller's task scope

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "handover_no": "...",
      "task_id": "...",
      "from_auditor_id": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<AuditHandover> | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/audit/handovers \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/audit/takeover

### 简介
支持方法: POST。

- `POST`: The task and handover rows are locked and revalidated before the handler, audit record, and event are written.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `handover_id` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "handover_id": 123,
    "action": "taken_over"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/audit/takeover \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/reopen

### 简介
支持方法: POST。

- `POST`: Reopen a completed design or retouch task under optimistic concurrency

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `target` | enum(design/audit/retouch) | 是 | - |
| `reason` | string | 是 | - |
| `expected_workflow_revision` | integer | 是 | - |
| `idempotency_key` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "workflow_revision": 123,
    "groups": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ResourceBundle | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/reopen \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/resource-bundle

### 简介
支持方法: GET。

- `GET`: Read task, SKU and retouch resource groups

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "workflow_revision": 123,
    "groups": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ResourceBundle | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/resource-bundle \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/resource-groups

### 简介
支持方法: GET。

- `GET`: Default response uses `view_mode=group` (one SKU resource-group card). A generated SKU-scoped shell is visible before any final asset revision exists; task- and retouch-scoped empty shells remain hidden. Resource role, exact file format, resource owner, or resource creation-time filters return `view_mode=flat` with matching `flat_items`. The top-level `q` remains the only keyword search.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `task_id` | query | integer | 否 | - |
| `sku_codes` | query | array<string> | 否 | Match any listed SKU exactly before pagination. Other supplied filters also apply. |
| `sku_code` | query | string | 否 | - |
| `task_no` | query | string | 否 | - |
| `creator_id` | query | integer | 否 | - |
| `resource_role` | query | enum(reference/source/final/default_style) | 否 | - |
| `format_category` | query | enum(image/design/pdf/video/archive) | 否 | Optional coarse resource format category. |
| `business_lane` | query | enum(normal/customization) | 否 | Optional task business category. `customization` means 定制; `normal` means 常规. |
| `q` | query | string | 否 | Searches task number |
| `file_format` | query | string | 否 | Exact lowercase file extension without a dot |
| `created_from` | query | string | 否 | Resource creation-time lower bound as RFC3339 or YYYY-MM-DD. |
| `created_to` | query | string | 否 | Resource creation-time upper bound as RFC3339 or YYYY-MM-DD. |
| `resource_owner_id` | query | integer | 否 | - |
| `task_type` | query | enum(original_product_development/new_product_development/sku_planning/retouch_task/customer_customization/regular_customization) | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ResourceGroupListResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/resource-groups \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/resource-groups/{id}

### 简介
支持方法: GET。

- `GET`: Read one resource group and its current revisions

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_id": 123,
    "scope_kind": "task",
    "lock_version": 123,
    "migration_incomplete": true,
    "created_at": "2026-04-25T10:30:41Z"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskAssetGroup | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/resource-groups/<id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PUT /v1/resource-groups/{id}/default-style

### 简介
支持方法: PUT。

- `PUT`: Requires scoped task.audit.decision. Binds one staged file from the actor and group, or records a removal. Completed tasks publish immediately. Active tasks publish on completion.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PUT` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `task_asset_id` | integer | 否 | - |
| `remove` | boolean | 否 | - |
| `expected_group_lock_version` | integer | 是 | - |
| `idempotency_key` | string | 是 | - |
| `reason` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "group_lock_version": 123,
    "revision_id": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | DefaultStyleUpdateResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X PUT https://api.example.com/v1/resource-groups/<id>/default-style \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/resource-groups/{id}/default-style/history

### 简介
支持方法: GET。

- `GET`: Requires both asset.view and scoped task.audit.decision. Pass the last returned revision ID as before_id to read older changes.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `before_id` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | DefaultStyleHistory | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/resource-groups/<id>/default-style/history \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/resource-groups/{id}/cost-reconciliation

### 简介
支持方法: GET。

- `GET`: Performs a live read-only ERP lookup after enforcing the caller's effective `asset.view` scope. The response keeps the system calculation and ERP observation separate and never mutates either source.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "product_management_record_id": 123,
    "sku_code": "string",
    "status": "matched",
    "checked_at": "2026-04-25T10:30:41Z",
    "message": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ProductCostReconciliation | 是 | Live read-only comparison between the retained system calculation and the current ERP observation. Neither value is overwritten by this read. |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/resource-groups/<id>/cost-reconciliation \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/resource-groups/{id}/revisions

### 简介
支持方法: GET。

- `GET`: Returns all revision states newest first (`revision_no DESC`, then `id DESC`) within the caller's effective `asset.view` scope, matching the resource-group detail contract. Responses use controlled task-asset preview URLs, and download URLs are present only when the caller also has scoped `asset.download`. Both capabilities use controlled `/v1/task-assets/{task_asset_id}/preview|download` access-service paths; this endpoint never returns raw object-storage addresses or signed URLs. Reference URLs are omitted unless the snapshot has a formal task-asset id. A reference whose snapshot storage ref or formal task-asset storage ref is `historical_unavailable` keeps immutable metadata but omits both URLs. The working/finalized revision ids are returned from the authoritative resource-group pointers.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ResourceGroupRevisionListResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/resource-groups/<id>/revisions \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/resource-groups/batch-download

### 简介
支持方法: POST。

- `POST`: Requires asset.download and applies the actor's effective task data scope. This is the default single/set resource download contract, not an export operation.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `group_ids` | array<integer> | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ResourceGroupBatchDownloadManifest | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/resource-groups/batch-download \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/sku-planning/image-upload-sessions

### 简介
支持方法: POST。

- `POST`: Stage one planning-SKU product image before task creation

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `client_create_id` | string | 是 | - |
| `client_item_id` | string | 是 | - |
| `filename` | string | 是 | - |
| `expected_size` | integer | 是 | - |
| `mime_type` | string | 否 | - |
| `file_hash` | string | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "session": {
      "id": "...",
      "task_id": "...",
      "asset_id": "...",
      "asset_type": "..."
    }
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | PlanningSKUImageUploadSessionResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/sku-planning/image-upload-sessions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/sku-planning/image-upload-sessions/{session_id}

### 简介
支持方法: GET。

- `GET`: Read a planning-SKU image staging session

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `session_id` | path | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": "string",
    "task_id": 123,
    "asset_id": 123,
    "asset_type": "reference"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | UploadSession | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/sku-planning/image-upload-sessions/<session_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/sku-planning/image-upload-sessions/{session_id}/complete

### 简介
支持方法: POST。

- `POST`: Complete staging and return an image_upload_ref

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `session_id` | path | string | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | object | 视接口 | OpenAPI 声明的整体对象。 |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {}
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/sku-planning/image-upload-sessions/<session_id>/complete \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/sku-planning/image-upload-sessions/{session_id}/abort

### 简介
支持方法: POST。

- `POST`: Abort an unbound planning-SKU image staging session

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `session_id` | path | string | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | object | 视接口 | OpenAPI 声明的整体对象。 |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": "string",
    "task_id": 123,
    "asset_id": 123,
    "asset_type": "reference"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | UploadSession | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/sku-planning/image-upload-sessions/<session_id>/abort \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/sku-planning/template.xlsx

### 简介
支持方法: GET。

- `GET`: Download the standard or ERP planning-SKU import template

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `erp` | query | boolean | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`

```json
"string"
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | string | 视接口 | OpenAPI 声明的整体对象。 |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/sku-planning/template.xlsx \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/sku-planning/parse-excel

### 简介
支持方法: POST。

- `POST`: Parse and validate an import workbook without creating a task

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `multipart/form-data`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `file` | string | 是 | - |
| `erp` | boolean | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "planning_sku_items": [
      "..."
    ],
    "errors": [
      "..."
    ],
    "valid": true
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | PlanningSKUExcelParseResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/sku-planning/parse-excel \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@example.xlsx"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/tasks/{id}/planning-skus/{item_id}

### 简介
支持方法: PATCH。

- `PATCH`: Create an immutable correction revision for a completed planning SKU

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `item_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `expected_version` | integer | 是 | - |
| `reason` | string | 是 | - |
| `description_spec` | string | 是 | - |
| `quantity` | integer | 是 | - |
| `target_price` | string | 否 | - |
| `note` | string | 否 | - |
| `reference_url` | string | 否 | - |
| `image_upload_ref` | string | 否 | - |
| `remove_image` | boolean | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_sku_item_id": 123,
    "version_no": 123,
    "description_spec": "string",
    "quantity": 123,
    "currency": "CNY"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | PlanningSKURevision | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/tasks/<id>/planning-skus/<item_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/planning-skus

### 简介
支持方法: GET。

- `GET`: Product images remain planning-SKU revision resources and are not projected as task resource-group attachments.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "task_no": "string",
    "task_status": "Completed",
    "workflow_revision": 123,
    "items": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | PlanningSKUCreateResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/planning-skus \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/planning-skus/export.xlsx

### 简介
支持方法: GET。

- `GET`: Export all planning SKUs for one task

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`

```json
"string"
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | string | 视接口 | OpenAPI 声明的整体对象。 |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/planning-skus/export.xlsx \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/planning-skus/export.xlsx

### 简介
支持方法: POST。

- `POST`: Export up to 5000 selected planning-SKU rows

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `task_ids` | array<integer> | 否 | - |
| `task_sku_item_ids` | array<integer> | 否 | - |

### 响应体 schema
成功响应: `200 application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`

```json
"string"
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | string | 视接口 | OpenAPI 声明的整体对象。 |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/planning-skus/export.xlsx \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/planning-skus/erp-retry

### 简介
支持方法: POST。

- `POST`: Queue retry for failed planning-SKU ERP projections

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "queued": 123,
    "resync": false
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/planning-skus/erp-retry \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/planning-skus/erp-resync

### 简介
支持方法: POST。

- `POST`: Explicitly queue ERP overwrite after a completed-SKU correction

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "queued": 123,
    "resync": true
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/planning-skus/erp-resync \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/trace-events

### 简介
支持方法: POST。

- `POST`: Authenticated frontend endpoint for recording page-view, visible-time and user-action events for both applications. usage.v1 payloads are bounded to 16 KiB (32 KiB request body); collection is best-effort and must not block business operations. outcome handed_off means the browser took responsibility for a download, not that a file was saved. The server enriches the record with session actor, client IP, user agent, and request trace ID. usage.v1 event timestamps use UTC server receipt time. Older business events retain their existing occurred_at behavior.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `event_type` | string | 是 | usage.v1 accepts page_view, page_engagement, or user_action; legacy business events remain supported. |
| `action` | string | 否 | - |
| `page_url` | string | 否 | - |
| `page_name` | string | 否 | - |
| `component_id` | string | 否 | - |
| `task_id` | integer | 否 | - |
| `task_module_id` | integer | 否 | - |
| `module_key` | string | 否 | - |
| `sku_code` | string | 否 | - |
| `task_sku_item_id` | integer | 否 | - |
| `asset_id` | integer | 否 | - |
| `design_asset_id` | integer | 否 | - |
| `task_asset_id` | integer | 否 | - |
| `integration_call_log_id` | integer | 否 | - |
| `resource_type` | string | 否 | - |
| `resource_id` | string | 否 | - |
| `outcome` | string | 否 | - |
| `payload` | UsageTelemetryPayload | 否 | Optional usage.v1 context shared by main-ops and asset-workbench. Existing legacy payloads remain accepted. The server derives actor identity from authentication. Application and automation fields are analytics hints, never proof of human activity or authorization. URLs omit query strings and fragments; usage.v1 stores only documented scalar fields and ignores unknown fields. No filenames, signed URLs, search values or request bodies. page.visible records capped visible intervals, not proof of active work. Browser download handoff is not completion. |
| `occurred_at` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "event_id": "string",
    "trace_id": "string",
    "event_source": "api"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | WorkflowTraceEvent | 否 | Lightweight business trace event used by the business tracing and AI insight page. |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/trace-events \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-management/sync-states

### 简介
支持方法: GET。

- `GET`: Observed ERP prices, including defaults assigned during SKU creation, never automatically become confirmed local or manual prices. Differences require explicit resolution; identity filing remains independent of cost confirmation.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `status` | query | enum(baseline/observe/pending/retry/conflict/synced/no_price) | 否 | - |
| `keyword` | query | string | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "sku_code": "...",
      "local_cost": "...",
      "erp_cost": "...",
      "revision": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  },
  "coverage": {
    "total": 123,
    "tracked": 123,
    "verified": 123,
    "conflicts": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<CostSyncState> | 否 | - |
| `pagination` | PaginationMeta | 否 | - |
| `coverage` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-management/sync-states \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/cost-management/sync-states/{sku}/resolve

### 简介
支持方法: POST。

- `POST`: Manual decisions use both local revision and ERP revision. A newer price returns 409. ERP choice updates canonical SKU and local mirrors atomically without echoing the price outbound. Local choice queues a cost-only write and remains pending until ERP readback agrees. Historical amounts are not bulk overwritten.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `sku` | path | string | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `revision` | integer | 是 | - |
| `erp_revision` | integer | 是 | - |
| `choice` | enum(local/erp) | 是 | - |
| `reason` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "accepted": true,
    "sku_code": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid decision |
| 409 | 见 `error.code` | 见 `deny_code` | A price changed; refresh before resolving |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Requires ERP management permission |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/cost-management/sync-states/<sku>/resolve \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-management/dashboard

### 简介
支持方法: GET。

- `GET`: Aggregates task and SKU cost issues into operator-facing groups. The dashboard reads the internal SKU cost projection, latest rule snapshots, and latest ERP cost verification trace; it does not mutate costs.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "total_records": 123,
    "total_count": 123,
    "unbound_iid_count": 123,
    "legacy_fallback_ratio": 12.3
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ProductCostDashboardResponse | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-management/dashboard \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-management/recalculation-runs

### 简介
支持方法: GET, POST。

- `GET`: List SKU cost recalculation runs
- `POST`: Creates a persistent cost recalculation run. Single mode previews synchronously; bulk modes may start in `previewing` and are polled through the run detail endpoint. The server re-reads current task/SKU cost projections and enforces the 300 item batch limit.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `status` | query | string | 否 | - |
| `mode` | query | enum(single/explicit/all_matching) | 否 | - |
| `created_by` | query | integer | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "run_no": "...",
      "status": "...",
      "mode": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<CostRecalculationRun> | 否 | - |
| `pagination` | PaginationMeta | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-management/recalculation-runs \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `mode` | enum(single/explicit/all_matching) | 是 | - |
| `product_management_record_id` | integer | 否 | Required for single mode unless the first `record_ids` entry is used. |
| `record_ids` | array<integer> | 否 | - |
| `sku_codes` | array<string> | 否 | Exact SKU codes for explicit mode. Each code must resolve to exactly one product-management record; missing or ambiguous codes are rejected. |
| `filters` | object | 否 | Server-side selection filter used by all_matching mode. |
| `issue_group` | string | 否 | - |
| `issue_tag` | string | 否 | - |
| `sync_erp` | boolean | 否 | Frontend hint for the quick-fix flow; ERP queueing still requires calling sync-erp after apply. |
| `force_manual` | boolean | 否 | Reserved. Current apply flow skips manual override and manual-quote rows by default. |
| `reason` | string | 否 | - |
| `description` | string | 否 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "run_no": "string",
    "status": "previewing",
    "mode": "single"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CostRecalculationRun | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid selection or batch limit exceeded |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/cost-management/recalculation-runs \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-management/recalculation-runs/{run_id}

### 简介
支持方法: GET。

- `GET`: Get a SKU cost recalculation run with preview items

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `run_id` | path | integer | 是 | - |
| `item_status` | query | enum(previewed/applied/skipped/conflict/failed/erp_queued/erp_synced/erp_failed) | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "run_no": "string",
    "status": "previewing",
    "mode": "single"
  },
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CostRecalculationRun | 否 | - |
| `pagination` | PaginationMeta | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Run not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-management/recalculation-runs/<run_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/cost-management/recalculation-runs/{run_id}/apply

### 简介
支持方法: POST。

- `POST`: Idempotently applies previewed run items. Rows are marked conflict when current cost drifted or another open run owns the same SKU cost projection.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `run_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "run": {
      "id": "...",
      "run_no": "...",
      "status": "...",
      "mode": "..."
    },
    "summary": {
      "total_count": "...",
      "previewed_count": "...",
      "applied_count": "...",
      "skipped_count": "..."
    }
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ApplyCostRecalculationRunResponse | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/cost-management/recalculation-runs/<run_id>/apply \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/cost-management/recalculation-runs/{run_id}/sync-erp

### 简介
支持方法: POST。

- `POST`: Uses the existing ERP base-data sync queue; run items move from `applied` to `erp_queued` and are completed by the base-sync worker callback.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `run_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "run": {
      "id": "...",
      "run_no": "...",
      "status": "...",
      "mode": "..."
    },
    "summary": {
      "total_count": "...",
      "previewed_count": "...",
      "applied_count": "...",
      "skipped_count": "..."
    }
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | SyncCostRecalculationRunERPResponse | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/cost-management/recalculation-runs/<run_id>/sync-erp \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/cost-management/recalculation-runs/{run_id}/cancel

### 简介
支持方法: POST。

- `POST`: Cancel an open SKU cost recalculation run

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `run_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "run_no": "string",
    "status": "previewing",
    "mode": "single"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CostRecalculationRun | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/cost-management/recalculation-runs/<run_id>/cancel \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-rule-bindings/skus

### 简介
支持方法: GET。

- `GET`: Reads task SKU identities including pending ERP filing. Uses active ERP style binding first, then active product style binding, and requires a currently effective rule in the selected group. Does not use historical cost matches or product-name inference. Catalog administrators only.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_group` | query | string | 是 | - |
| `keyword` | query | string | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "sku_code": "...",
      "product_name": "...",
      "style_code": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | PaginationMeta | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Missing rule group |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Requires catalog.manage |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-rule-bindings/skus \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-rule-bindings

### 简介
支持方法: GET, POST。

- `GET`: Lists active or inactive mappings from normalized ERP style i_id values to internal cost rule groups. Matching order in the pricing path is ERP i_id, then task product_i_id, then legacy text alias fallback.
- `POST`: Creates one binding. The backend normalizes `i_id_raw`, requires the target rule group to exist as an active `cost_rules.category_code`, and enforces active normalized i_id uniqueness.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `keyword` | query | string | 否 | - |
| `q` | query | string | 否 | - |
| `rule_group` | query | string | 否 | - |
| `is_active` | query | boolean | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "i_id_raw": "...",
      "normalized_i_id": "...",
      "rule_group": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<CostRuleBinding> | 否 | - |
| `pagination` | PaginationMeta | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-rule-bindings \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `i_id_raw` | string | 是 | - |
| `rule_group` | string | 是 | - |
| `display_name` | string | 否 | - |
| `source` | string | 否 | - |
| `is_active` | boolean | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "i_id_raw": "string",
    "normalized_i_id": "string",
    "rule_group": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CostRuleBinding | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid binding payload |
| 409 | 见 `error.code` | 见 `deny_code` | Active normalized i_id already has a binding |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/cost-rule-bindings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-rule-bindings/unbound-candidates

### 简介
支持方法: GET。

- `GET`: Returns every normalized i_id with no active binding. Historical cost snapshots are grouped into unique, conflicting, or unmatched evidence so the UI never presents a conflicting inferred mapping as safe.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `keyword` | query | string | 否 | - |
| `q` | query | string | 否 | - |
| `limit` | query | integer | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "normalized_i_id": "...",
      "suggested_rule_groups": "...",
      "suggested_group_count": "...",
      "mapping_confidence": "...",
      "match_count": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<UnboundCostRuleCandidate> | 否 | - |
| `pagination` | PaginationMeta | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-rule-bindings/unbound-candidates \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/cost-rule-bindings/{id}

### 简介
支持方法: PATCH。

- `PATCH`: Updates a binding. If `i_id_raw` changes, the backend recomputes `normalized_i_id`; active uniqueness and active rule-group validation are enforced again.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `i_id_raw` | string | 否 | - |
| `rule_group` | string | 否 | - |
| `display_name` | string | 否 | - |
| `source` | string | 否 | - |
| `is_active` | boolean | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "i_id_raw": "string",
    "normalized_i_id": "string",
    "rule_group": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CostRuleBinding | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid binding payload |
| 404 | 见 `error.code` | 见 `deny_code` | Binding not found |
| 409 | 见 `error.code` | 见 `deny_code` | Active normalized i_id already has a binding |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/cost-rule-bindings/<id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-management/sku-costs

### 简介
支持方法: GET。

- `GET`: Reads canonical task_sku_items from Completed or Archived tasks, including historical and newly completed SKUs, without importing unrelated ERP products. Ordinary page requests use keyset pagination. counts_only returns totals across all cursors and review states for the same keyword, exact SKU and sync status filters. ERP observations may lag; synced requires direct ERP readback. No writes or ERP calls occur while listing.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `sku_codes` | query | array<string> | 否 | Match any listed SKU exactly before pagination. Other supplied filters also apply. |
| `keyword` | query | string | 否 | - |
| `status` | query | string | 否 | - |
| `review_state` | query | enum(pending/reviewed/all) | 否 | Defaults to pending. Reviewed means the latest human audit matches current business values and there is no ERP conflict. Filtering precedes keyset page selection; automatic ERP convergence alone is not a human review. |
| `counts_only` | query | boolean | 否 | - |
| `before_id` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "task_id": "...",
      "sku_code": "...",
      "product_name": "...",
      "style_code": "...",
      "revision": "..."
    }
  ],
  "counts": {
    "total": 123,
    "pending": 123
  },
  "next_before_id": 123,
  "refreshed_at": "2026-04-25T10:30:41Z"
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<CostMaintenanceRow> | 否 | - |
| `counts` | object | 否 | Present on counts_only requests. Pending includes unresolved ERP conflicts and invalidated reviews. |
| `next_before_id` | integer | 否 | - |
| `refreshed_at` | string | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-management/sku-costs \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/cost-management/sku-costs/{id}/maintain

### 简介
支持方法: POST。

- `POST`: Requires BOTH catalog.manage and erp.manage. Confirm carries no editable fields and approves the currently displayed system price. Modify requires a structured reason; changes identity/specifications and/or price with before/after audit. Canonical fields, mirrors, audit and durable cost-sync intent commit atomically. Direct ERP availability and the displayed ERP baseline are checked before commit. Stale local or ERP data returns 409 without changes. System commit precedes eventual ERP convergence; ERP changes become explicit conflicts. Product metadata edits queue the existing base-data worker; cost-only confirmation never replays product metadata. Does not change task workflow, source assets, stock or historical snapshots.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `action` | enum(confirm/modify) | 是 | - |
| `token` | string | 是 | - |
| `revision` | integer | 是 | - |
| `erp_cost` | number | 是 | - |
| `acknowledged_price` | number | 否 | Explicitly chosen effective price. Required when either the existing Yongbo price or the resulting price differs from the observed ERP price. Must match the resulting price at four decimal places. |
| `reason_code` | enum(area_incorrect/style_binding_incorrect/cost_incorrect/other) | 否 | Required for modify; other requires reason_detail. |
| `reason_detail` | string | 否 | - |
| `product_name` | string | 否 | - |
| `style_code` | string | 否 | Changes only this SKU's explicit style identity. Target must already have an active cost-rule binding. |
| `width_cm` | number | 否 | - |
| `height_cm` | number | 否 | - |
| `area_m2` | number | 否 | - |
| `cost_input` | CostInput | 否 | Structured inputs for one SKU sales unit. Total/layout/face-list areas already include all pieces. Order quantity never multiplies the resulting SKU unit cost. Stored in SKU variant_json.cost_input; patch via cost_input. |
| `cost_price` | number | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_id": 123,
    "sku_code": "string",
    "product_name": "string",
    "style_code": "string",
    "revision": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CostMaintenanceRow | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid fields or missing reason. |
| 403 | 见 `error.code` | 见 `deny_code` | Missing maintenance or ERP management permission. |
| 404 | 见 `error.code` | 见 `deny_code` | Completed SKU not found. |
| 409 | 见 `error.code` | 见 `deny_code` | Local fields or ERP baseline changed |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/cost-management/sku-costs/<id>/maintain \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/cost-management/maintenance-logs

### 简介
支持方法: GET。

- `GET`: Includes confirmations and modifications, structured reason codes, actor, time and before/after values. Dedicated SKU and reason indexes support subsequent statistics. Page numbers over 200 require a narrower SKU/reason filter.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `keyword` | query | string | 否 | SKU prefix |
| `reason_code` | query | string | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "task_id": "...",
      "operator_id": "...",
      "operator_name": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<CostMaintenanceLog> | 否 | - |
| `pagination` | PaginationMeta | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/cost-management/maintenance-logs \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/reference-upload-sessions

### 简介
支持方法: POST。

- `POST`: Canonical pre-task reference upload entry. Returns an OSS direct single-part or multipart plan chosen from the configured part-size threshold; the remote plan is present only as fallback when OSS direct planning is unavailable.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `created_by` | integer | 否 | Deprecated and ignored. The backend always uses the authenticated session actor. |
| `filename` | string | 是 | - |
| `expected_size` | integer | 是 | Required exact file size in bytes. Pre-task reference uploads reject values above 300 MB and verify the final OSS object length. |
| `mime_type` | string | 否 | - |
| `file_hash` | string | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "session": {
      "id": "...",
      "task_id": "...",
      "asset_id": "...",
      "asset_type": "..."
    },
    "remote": {
      "upload_id": "...",
      "file_id": "...",
      "base_url": "...",
      "upload_url": "..."
    },
    "oss_direct": {
      "mode": "...",
      "object_key": "...",
      "expires_at": "...",
      "method": "...",
      "required_upload_content_type": "..."
    },
    "complete_endpoint": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CreateTaskReferenceUploadSessionResponseData | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request payload |
| 401 | 见 `error.code` | 见 `deny_code` | Authentication required |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/reference-upload-sessions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/reference-upload-sessions/{session_id}

### 简介
支持方法: GET。

- `GET`: Get task reference upload session

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `session_id` | path | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": "string",
    "task_id": 123,
    "asset_id": 123,
    "asset_type": "reference"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | UploadSession | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Upload session not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/reference-upload-sessions/<session_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/reference-upload-sessions/{session_id}/complete

### 简介
支持方法: POST。

- `POST`: Finalizes the returned OSS plan, verifies that the expected object exists and matches the declared size, then returns the normalized `ref_object` for `POST /v1/tasks`.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `session_id` | path | string | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `completed_by` | integer | 否 | Deprecated and ignored. The backend always uses the authenticated session actor. |
| `file_hash` | string | 否 | - |
| `upload_content_type` | string | 否 | - |
| `oss_upload_id` | string | 否 | - |
| `oss_object_key` | string | 否 | - |
| `oss_parts` | array<object> | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "session": {
      "id": "...",
      "task_id": "...",
      "asset_id": "...",
      "asset_type": "..."
    },
    "reference_file_ref": "string",
    "storage_ref": {
      "ref_id": "...",
      "asset_id": "...",
      "owner_type": "...",
      "owner_id": "..."
    },
    "ref_object": {
      "asset_id": "...",
      "source": "..."
    }
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CompleteTaskReferenceUploadSessionResponseData | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid upload completion |
| 404 | 见 `error.code` | 见 `deny_code` | Upload session not found |
| 409 | 见 `error.code` | 见 `deny_code` | Upload session already terminal |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/reference-upload-sessions/<session_id>/complete \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/reference-upload-sessions/{session_id}/abort

### 简介
支持方法: POST。

- `POST`: Abort task reference upload session

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `session_id` | path | string | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `cancelled_by` | integer | 否 | Deprecated and ignored. The backend always uses the authenticated session actor. |
| `remark` | string | 否 | - |
| `oss_object_key` | string | 否 | Direct-upload object key returned by the session plan. Used for validated cleanup. |
| `oss_upload_id` | string | 否 | Multipart upload id returned by the session plan. Used to abort unfinished multipart data. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": "string",
    "task_id": 123,
    "asset_id": 123,
    "asset_type": "reference"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | UploadSession | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Upload session not found |
| 409 | 见 `error.code` | 见 `deny_code` | Upload session is terminal |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/reference-upload-sessions/<session_id>/abort \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/task-assets/{task_asset_id}/download

### 简介
支持方法: GET。

- `GET`: Resolves `task_asset_id` against `task_assets.id`, not `design_assets.id`. The row must remain active, bound, and referenced by at least one resource-group revision. Authorization requires scoped `asset.download` for the owning task. Raw object-storage addresses are never returned. An explicit historical-unavailable tombstone returns 410.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `task_asset_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "source_version": "string",
    "content_id": "string",
    "rendition": "thumbnail",
    "state": "ready"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetDownloadInfo | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 410 | 见 `error.code` | 见 `deny_code` | Immutable task-asset metadata exists but the original object is historically unavailable. |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/task-assets/<task_asset_id>/download \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/task-assets/{task_asset_id}/preview

### 简介
支持方法: GET。

- `GET`: Resolves `task_asset_id` against `task_assets.id`, not `design_assets.id`. The row must remain active, bound, and referenced by at least one resource-group revision. Bound files require scoped `asset.view`. A derived preview must match this exact source version and never masks an explicit historical-unavailable tombstone on the original.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rendition` | query | enum(preview/thumbnail) | 否 | - |
| `task_asset_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "source_version": "string",
    "content_id": "string",
    "rendition": "thumbnail",
    "state": "ready"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetDownloadInfo | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | Preview metadata is not available for this exact task-asset version. |
| 410 | 见 `error.code` | 见 `deny_code` | Immutable task-asset metadata exists but the original object is historically unavailable. |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/task-assets/<task_asset_id>/preview \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/prepare-product-codes

### 简介
支持方法: POST。

- `POST`: Allocates unique default product codes for task-create UIs. Default format is selected by `sku_code_type`: `regular` allocates `CG + {CATEGORY_LETTER} + {6-digit sequence}` and `customization` allocates `DZ + {CATEGORY_LETTER} + {6-digit sequence}`. This endpoint does not require frontend code-rule/template selection and is available only for `new_product_development`. Planning-SKU codes use the dedicated versioned code-rule engine.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `task_type` | enum(new_product_development) | 是 | - |
| `business_lane` | enum(normal/customization) | 否 | Canonical lane selector. Controls default SKU prefix (`CG` for `normal`, `DZ` for `customization`). |
| `category_code` | string | 否 | Required when `batch_items` is omitted. |
| `sku_code_type` | enum(regular/customization) | 否 | Automatic SKU code type. `regular` allocates `CG` codes; `customization` allocates `DZ` codes. |
| `count` | integer | 否 | Defaults to 1 when omitted. Used only when `batch_items` is omitted. |
| `batch_items` | array<object> | 否 | If provided, backend allocates one code per item and ignores top-level `count`. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "codes": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | PrepareTaskProductCodesResponse | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid task type/category/count payload |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/prepare-product-codes \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks

### 简介
支持方法: GET, POST。

- `GET`: Returns V8 task rows, stable organization IDs, workflow revision, allowed actions and current resource summaries. Organization names are display-only.
- `POST`: Creates one task under the V8 contract. - `original_product_development` and `new_product_development` enter the unified design workflow. - `retouch_task` completes when all retouch requirements have final products. - `sku_planning` accepts 1-200 `planning_sku_items`, allocates collision-safe ranges using the retired purchase-task format (`CG|DZ` + category letter + 6 digits), and returns only after the task is `Completed`. - task ownership uses stable `owner_department_id` and `owner_team_id`; organization names are display-only. - planning-SKU product images must be staged through the dedicated image-upload-session API and never enter task resource groups.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / 主流程读全量可见。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `person_id` | query | integer | 否 | - |
| `person_role` | query | enum(related/handler/creator/designer/auditor/audit_history/approved/returned/released/handover_from/handover_to/custom_review...) | 否 | Requires person_id. Defaults to related, the union of current links and recorded business actions. Audit history includes legacy customization decisions. Submitted and uploaded use recorded actions, not current assignment. Automatic previews, maintenance, synchronization, and abandoned uploads do not count. Post_close includes recorded file changes after completion. Handler is active responsibility with designer fallback. On pending takeover tasks the handover roles refer to the outstanding transfer. Independent creator, designer and auditor constraints intersect with this filter. |
| `nodes` | query | array<enum(Draft/PendingAssign/Assigned/design/retouch/unclaimed/claimed/handover/Completed/Archived/Cancelled/Blocked...)> | 否 | Union of exact workflow nodes. Other covers remaining legacy states. Mutually exclusive with status, audit_state and auditor_id. |
| `business_lane` | query | enum(normal/customization) | 否 | - |
| `designer_empty` | query | boolean | 否 | - |
| `owner_department` | query | string | 否 | Legacy name filter. Prefer owner_department_id. |
| `owner_org_team` | query | string | 否 | Legacy name filter. Prefer owner_team_id. |
| `status` | query | array<enum(Draft/PendingAssign/Assigned/InProgress/PendingAudit/Completed/Archived/Cancelled/Blocked)> | 否 | - |
| `task_type` | query | array<enum(original_product_development/new_product_development/retouch_task/sku_planning/customer_customization/regular_customization/purchase_task)> | 否 | - |
| `creator_id` | query | integer | 否 | - |
| `audit_state` | query | enum(unclaimed/claimed/handover) | 否 | Restrict to PendingAudit tasks without a reviewer or pending handover (unclaimed), with a current reviewer (claimed), or awaiting takeover (handover). |
| `auditor_id` | query | integer | 否 | Current reviewer user ID. Implies PendingAudit and claimed. Incompatible with unclaimed, handover or a status filter excluding PendingAudit. |
| `designer_id` | query | integer | 否 | - |
| `owner_department_id` | query | integer | 否 | - |
| `owner_team_id` | query | integer | 否 | - |
| `priority` | query | enum(normal/high/drawing) | 否 | - |
| `filter` | query | enum(mine) | 否 | `mine` returns non-terminal work created by the actor or currently requiring the actor as handler/designer. The active queue starts at the 2026-06-30 business cutover so pre-cutover legacy backlog remains available through advanced filters without polluting personal work. Historical designer participation and terminal records remain searchable from the full or archived task lists. |
| `overdue` | query | boolean | 否 | - |
| `operational_bucket` | query | enum(active_tasks/design_pending/pending_audit/handover/customization_in_progress/overdue/due_today/today_created) | 否 | Applies the exact task predicate used by the matching operations-dashboard count. Date buckets use Asia/Shanghai day boundaries and still respect the caller's task data scope. |
| `date_from` | query | string | 否 | - |
| `date_to` | query | string | 否 | - |
| `keyword` | query | string | 否 | Searches task number, task title, every child SKU code/name, task participants and indexed resource text. Multiple task/SKU codes separated by whitespace (including newlines), commas (English or Chinese), semicolons (English or Chinese), or Chinese enumeration commas match any listed code exactly, including child SKUs; duplicate codes and matching tasks are deduplicated, and data scope, filters and pagination still apply. List mode requires every token to contain ASCII letters and digits with optional hyphens, underscores or dots; other input retains phrase search. Single full child codes use indexed exact/prefix recall; numeric fragments of at least two characters are constrained to child SKU codes, while text fragments, including Chinese product names containing digits, use the ngram search document. |
| `name_only` | query | boolean | 否 | Restrict keyword to the task product name or any one child SKU full or short name. All whitespace-separated terms must occur literally in the same name in any order. With no keyword this filter has no effect. |
| `sort` | query | enum(created_at/-created_at/updated_at/-updated_at/due_at/-due_at/task_no/-task_no) | 否 | Stable list order. `updated_at` uses the latest business activity time from the task event chain; ERP filing, automatic image sync, background cost acknowledgements and maintenance-only row updates are ignored. Tasks without business events use their creation time. Every order uses task ID as a deterministic tie-breaker. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "task_no": "...",
      "task_type": "...",
      "task_status": "...",
      "workflow_revision": "...",
      "allowed_actions": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<TaskListItem> | 否 | - |
| `pagination` | PaginationMeta | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | any | 视接口 | OpenAPI 声明的整体对象。 |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {}
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | any | 是 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/cost-specification-todos

### 简介
支持方法: GET。

- `GET`: Creator-only, task.view-scoped rows in PendingAudit or Completed whose current effective scheme requires area and whose authoritative per-SKU/task geometry is incomplete. Reading notifications never clears this queue. Piece, set and manual schemes do not require area merely because dimensions are absent. No historical data is rewritten.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "task_id": "...",
      "task_no": "...",
      "task_status": "...",
      "sku_item_id": "...",
      "sku_code": "...",
      "product_name": "..."
    }
  ],
  "total": 123,
  "page": 123,
  "page_size": 123
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<TaskCostSpecification> | 是 | - |
| `total` | integer | 是 | - |
| `page` | integer | 是 | - |
| `page_size` | integer | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | Missing task.view capability. |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/cost-specification-todos \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/cost-specifications

### 简介
支持方法: GET, PATCH。

- `GET`: Read task-scoped pricing geometry and correction access
- `PATCH`: Requires task.create for the creator's own drawing task within its stable scope, or scoped catalog.manage; task.view must also cover the task. Supports original-product, new-product and retouch tasks; planning/purchase tasks and Archived/Cancelled tasks are read-only. Only geometry, token and mandatory reason are accepted; processing choices, product identity, binding and monetary values are preserved. A correction becomes pending cost review. Before a canonical SKU exists, only total area is supported (minimum 0.0001 square metre). Legacy dimension mirrors are bounded to 999999.9999 centimetres and square metres. The correction appends task/audit history and never enqueues price/ERP writes or changes completion state.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "task_id": "...",
      "task_no": "...",
      "task_status": "...",
      "sku_item_id": "...",
      "sku_code": "...",
      "product_name": "..."
    }
  ],
  "total": 123,
  "page": 123,
  "page_size": 123
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<TaskCostSpecification> | 是 | - |
| `total` | integer | 是 | - |
| `page` | integer | 是 | - |
| `page_size` | integer | 是 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | Task outside task.view scope. |
| 404 | 见 `error.code` | 见 `deny_code` | Task not found. |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/cost-specifications \
  -H "Authorization: Bearer $TOKEN"
```

#### PATCH 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `sku_item_id` | integer | 是 | - |
| `token` | string | 是 | - |
| `reason` | string | 是 | - |
| `cost_input` | CostInput | 是 | Structured inputs for one SKU sales unit. Total/layout/face-list areas already include all pieces. Order quantity never multiplies the resulting SKU unit cost. Stored in SKU variant_json.cost_input; patch via cost_input. |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "task_id": "...",
      "task_no": "...",
      "task_status": "...",
      "sku_item_id": "...",
      "sku_code": "...",
      "product_name": "..."
    }
  ],
  "total": 123,
  "page": 123,
  "page_size": 123
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<TaskCostSpecification> | 是 | - |
| `total` | integer | 是 | - |
| `page` | integer | 是 | - |
| `page_size` | integer | 是 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid geometry |
| 403 | 见 `error.code` | 见 `deny_code` | Creator/catalog scope or task state does not permit correction. |
| 404 | 见 `error.code` | 见 `deny_code` | Task or SKU not found. |
| 409 | 见 `error.code` | 见 `deny_code` | Geometry or task changed; refresh before saving. |

##### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/tasks/<id>/cost-specifications \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/node-counts

### 简介
支持方法: GET。

- `GET`: Same constraints and task-view scope as GET /v1/tasks. Each task contributes to exactly one node and total. Missing keys are zero. Omit node constraints to preview all available nodes.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `person_id` | query | integer | 否 | - |
| `person_role` | query | enum(related/handler/creator/designer/auditor/audit_history/approved/returned/released/handover_from/handover_to/custom_review...) | 否 | Requires person_id. Defaults to related, the union of current links and recorded business actions. Audit history includes legacy customization decisions. Submitted and uploaded use recorded actions, not current assignment. Automatic previews, maintenance, synchronization, and abandoned uploads do not count. Post_close includes recorded file changes after completion. Handler is active responsibility with designer fallback. On pending takeover tasks the handover roles refer to the outstanding transfer. Independent creator, designer and auditor constraints intersect with this filter. |
| `nodes` | query | array<enum(Draft/PendingAssign/Assigned/design/retouch/unclaimed/claimed/handover/Completed/Archived/Cancelled/Blocked...)> | 否 | Union of exact workflow nodes. Other covers remaining legacy states. Mutually exclusive with status, audit_state and auditor_id. |
| `business_lane` | query | enum(normal/customization) | 否 | - |
| `designer_empty` | query | boolean | 否 | - |
| `owner_department` | query | string | 否 | Legacy name filter. Prefer owner_department_id. |
| `owner_org_team` | query | string | 否 | Legacy name filter. Prefer owner_team_id. |
| `status` | query | array<enum(Draft/PendingAssign/Assigned/InProgress/PendingAudit/Completed/Archived/Cancelled/Blocked)> | 否 | - |
| `task_type` | query | array<enum(original_product_development/new_product_development/retouch_task/sku_planning/customer_customization/regular_customization/purchase_task)> | 否 | - |
| `creator_id` | query | integer | 否 | - |
| `audit_state` | query | enum(unclaimed/claimed/handover) | 否 | Restrict to PendingAudit tasks without a reviewer or pending handover (unclaimed), with a current reviewer (claimed), or awaiting takeover (handover). |
| `auditor_id` | query | integer | 否 | Current reviewer user ID. Implies PendingAudit and claimed. Incompatible with unclaimed, handover or a status filter excluding PendingAudit. |
| `designer_id` | query | integer | 否 | - |
| `owner_department_id` | query | integer | 否 | - |
| `owner_team_id` | query | integer | 否 | - |
| `priority` | query | enum(normal/high/drawing) | 否 | - |
| `filter` | query | enum(mine) | 否 | `mine` returns non-terminal work created by the actor or currently requiring the actor as handler/designer. The active queue starts at the 2026-06-30 business cutover so pre-cutover legacy backlog remains available through advanced filters without polluting personal work. Historical designer participation and terminal records remain searchable from the full or archived task lists. |
| `overdue` | query | boolean | 否 | - |
| `operational_bucket` | query | enum(active_tasks/design_pending/pending_audit/handover/customization_in_progress/overdue/due_today/today_created) | 否 | Applies the exact task predicate used by the matching operations-dashboard count. Date buckets use Asia/Shanghai day boundaries and still respect the caller's task data scope. |
| `date_from` | query | string | 否 | - |
| `date_to` | query | string | 否 | - |
| `keyword` | query | string | 否 | Searches task number, task title, every child SKU code/name, task participants and indexed resource text. Multiple task/SKU codes separated by whitespace (including newlines), commas (English or Chinese), semicolons (English or Chinese), or Chinese enumeration commas match any listed code exactly, including child SKUs; duplicate codes and matching tasks are deduplicated, and data scope, filters and pagination still apply. List mode requires every token to contain ASCII letters and digits with optional hyphens, underscores or dots; other input retains phrase search. Single full child codes use indexed exact/prefix recall; numeric fragments of at least two characters are constrained to child SKU codes, while text fragments, including Chinese product names containing digits, use the ngram search document. |
| `name_only` | query | boolean | 否 | Restrict keyword to the task product name or any one child SKU full or short name. All whitespace-separated terms must occur literally in the same name in any order. With no keyword this filter has no effect. |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {}
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/node-counts \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/filter-options

### 简介
支持方法: GET。

- `GET`: Returns task-derived participant, creator, designer, current auditor, owner-department, and owner-team options within the caller's explicit task-view scope. It does not expose the global organization master.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "creators": [
      "..."
    ],
    "designers": [
      "..."
    ],
    "auditors": [
      "..."
    ],
    "owner_departments": [
      "..."
    ],
    "owner_teams": [
      "..."
    ],
    "participants": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskFilterOptions | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/filter-options \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}

### 简介
支持方法: GET。

- `GET`: Returns the V8 task read model with stable organization IDs, workflow revision, backend-derived allowed actions and the resource-group projection. Legacy file-version pointers are not business-resource authority.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / 主流程读全量可见。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {}
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskReadModel | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | `PERMISSION_DENIED` with `deny_code` such as `task_out_of_department_scope` or `task_out_of_team_scope`. |
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/product-info

### 简介
支持方法: GET, PATCH。

- `GET`: Returns task-scoped product/business fields used by frontend product panel.
- `PATCH`: Partial update of task-scoped product fields; omitted fields remain unchanged. Requires `catalog.manage`; the service also verifies the task's stable organization-ID scope.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "product_id": 123,
    "sku_code": "string",
    "product_name": "string",
    "product_name_snapshot": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/product-info \
  -H "Authorization: Bearer $TOKEN"
```

#### PATCH 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `operator_id` | integer | 否 | - |
| `product_name` | string | 否 | Clean product-name edit field. Updates task product snapshot and participates in ERP filing. |
| `product_name_snapshot` | string | 否 | Compatibility alias for `product_name`. |
| `i_id` | string | 否 | Canonical Jushuitan product style/family i_id. Prefer this over legacy category/category_code fields. |
| `product_i_id` | string | 否 | Compatibility alias for `i_id`. |
| `product_selection` | TaskProductSelectionContext | 否 | Full original-product provenance contract for task read and detail views. It extends the lightweight summary with the local matched mapping snapshot and an additive ERP Bridge product snapshot. |
| `category` | string | 否 | - |
| `category_id` | integer | 否 | - |
| `category_code` | string | 否 | - |
| `spec_text` | string | 否 | - |
| `design_requirement` | string | 否 | Editable demand text. For original-product tasks backend maps this as an alias to `change_request`; for new-product and retouch tasks it writes `design_requirement`. |
| `change_request` | string | 否 | Editable original-product change request. For new-product and retouch tasks backend accepts it as a compatibility alias of `design_requirement`. |
| `material` | string | 否 | - |
| `size_text` | string | 否 | - |
| `reference_link` | string | 否 | - |
| `reference_file_refs` | array<ReferenceFileRef> | 否 | - |
| `note` | string | 否 | - |
| `trigger_filing` | boolean | 否 | Optional active sync switch. When true, backend forces ERP filing evaluation immediately; otherwise new-product tasks auto-file on product-info/business-info patch per backend policy. |
| `remark` | string | 否 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_id": 123,
    "demand_text": "string",
    "copy_text": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskDetail | 否 | Task supplemental demand information. Field names follow `domain.TaskDetail` json tags in `domain/task.go`. |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | `PERMISSION_DENIED` with task-action `deny_code` details when the actor is outside the allowed org scope. |

##### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/tasks/<id>/product-info \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/cost-info

### 简介
支持方法: GET, PATCH。

- `GET`: Returns task-scoped cost fields and governance light metadata.
- `PATCH`: Partial update of task-scoped cost fields; omitted fields remain unchanged. Requires `catalog.manage`; the service also verifies the task's stable organization-ID scope.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "cost_price": 12.3,
    "estimated_cost": 12.3,
    "cost_rule_id": 123,
    "cost_rule_name": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/cost-info \
  -H "Authorization: Bearer $TOKEN"
```

#### PATCH 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `operator_id` | integer | 否 | - |
| `cost_price` | number | 否 | - |
| `cost_rule_id` | integer | 否 | - |
| `cost_rule_name` | string | 否 | - |
| `cost_rule_source` | string | 否 | - |
| `manual_cost_override` | boolean | 否 | - |
| `manual_cost_override_reason` | string | 否 | - |
| `remark` | string | 否 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_id": 123,
    "demand_text": "string",
    "copy_text": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskDetail | 否 | Task supplemental demand information. Field names follow `domain.TaskDetail` json tags in `domain/task.go`. |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | `PERMISSION_DENIED` with task-action `deny_code` details when the actor is outside the allowed org scope. |

##### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/tasks/<id>/cost-info \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/tasks/{id}/sku-items/{sku_item_id}

### 简介
支持方法: PATCH。

- `PATCH`: Updates row-scoped batch SKU fields such as product name, ERP product i_id, specification, dimensions, quantity, design requirement, and reference images. `catalog.manage` may update rows within its stable data scope; `task.create` may update only rows belonging to a task created by the current actor. Supplying or changing `product_i_id` writes it into the row `variant_json` and triggers ERP filing evaluation. Per-SKU cost remains governed by the separate `cost-info` endpoint.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `sku_item_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `operator_id` | integer | 否 | - |
| `product_name` | string | 否 | - |
| `i_id` | string | 否 | - |
| `product_i_id` | string | 否 | - |
| `spec_text` | string | 否 | - |
| `size_text` | string | 否 | - |
| `width` | number | 否 | Task width in centimetres; converted server-side before rule evaluation. |
| `height` | number | 否 | Task height in centimetres; converted server-side before rule evaluation. |
| `area` | number | 否 | Task billable area in square metres. |
| `cost_input` | CostInput | 否 | Structured inputs for one SKU sales unit. Total/layout/face-list areas already include all pieces. Order quantity never multiplies the resulting SKU unit cost. Stored in SKU variant_json.cost_input; patch via cost_input. |
| `quantity` | integer | 否 | - |
| `design_requirement` | string | 否 | - |
| `reference_file_refs` | array<ReferenceFileRef> | 否 | - |
| `trigger_filing` | boolean | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_id": 123,
    "sequence_no": 123,
    "sku_code": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskSKUItem | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | `PERMISSION_DENIED` with task-action `deny_code` details when the actor is outside the allowed org scope. |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/tasks/<id>/sku-items/<sku_item_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/tasks/{id}/sku-items/{sku_item_id}/cost-info

### 简介
支持方法: PATCH。

- `PATCH`: Saves one SKU manual cost. With sync_baseline, validates a fresh ERP read and the local revision, then atomically saves the price and queues cost-only synchronization, including an explicitly reviewed existing conflict. A stale baseline returns 409 without saving. Without a baseline, legacy callers retain conservative asynchronous conflict handling. Success means local persistence, not ERP delivery; inspect the task-scoped cost-sync state. catalog.manage may update rows within its stable data scope; task.create may update only rows belonging to an active task created by the current actor. This does not grant global ERP or cost-rule management.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `sku_item_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `operator_id` | integer | 否 | - |
| `cost_price` | number | 否 | - |
| `manual_cost_override` | boolean | 否 | - |
| `manual_cost_override_reason` | string | 否 | - |
| `remark` | string | 否 | - |
| `sync_baseline` | CostEditBaseline | 否 | Optimistic baseline obtained from the task-scoped cost-sync endpoint with refresh=true. A null ERP price means an observed empty price, not a failed read. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_id": 123,
    "sequence_no": 123,
    "sku_code": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskSKUItem | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | `PERMISSION_DENIED` with task-action `deny_code` details when the actor is outside the allowed org scope. |
| 409 | 见 `error.code` | 见 `deny_code` | Local or ERP price changed since the edit baseline. No manual price is saved; refresh and review before retrying. |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/tasks/<id>/sku-items/<sku_item_id>/cost-info \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/sku-items/{sku_item_id}/cost-sync

### 简介
支持方法: GET。

- `GET`: Enforces the task detail read scope and exact SKU membership. Read-only; refresh=true also reads ERP directly to prepare an optimistic manual edit baseline. Default reads persisted status only and is suitable for polling.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `sku_item_id` | path | integer | 是 | - |
| `refresh` | query | boolean | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "state": {},
    "baseline": {},
    "erp_available": true,
    "message": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskCostSyncView | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | Task outside actor scope |
| 404 | 见 `error.code` | 见 `deny_code` | Task or SKU membership not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/sku-items/<sku_item_id>/cost-sync \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/cost-quote/preview

### 简介
支持方法: POST。

- `POST`: Runs cost-rule preview using task defaults plus optional request overrides.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `operator_id` | integer | 否 | - |
| `category_id` | integer | 否 | - |
| `category_code` | string | 否 | - |
| `width` | number | 否 | Task width override in centimetres; converted server-side before rule evaluation. |
| `height` | number | 否 | Task height override in centimetres; converted server-side before rule evaluation. |
| `area` | number | 否 | Task billable-area override in square metres. |
| `quantity` | integer | 否 | - |
| `process` | string | 否 | - |
| `notes` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "calculation": {
      "status": "...",
      "input": "...",
      "area_m2": "...",
      "billable_quantity": "..."
    },
    "matched_rule": {},
    "matched_rule_id": 123,
    "matched_rule_version": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CostRulePreviewResponse | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/cost-quote/preview \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/tasks/{id}/business-info

### 简介
支持方法: PATCH。

- `PATCH`: Maintains the task's editable business information. `catalog.manage` may update tasks in its stable data scope. `task.create` may update ordinary fields only for a task created by the current actor. Completed, archived, and cancelled tasks are immutable through this endpoint. Manual cost, cost-rule selection, and forced filing controls remain restricted to `catalog.manage`. When category plus minimal width/height/area/quantity/process inputs are present, the backend also triggers skeleton cost preview and persists `estimated_cost`, rule provenance, governed `matched_rule_version`, and manual-review state. Existing-product tasks may also persist or rebind `product_selection` here so the selected product stays traceable back to local mapped-search provenance and optional ERP Bridge external snapshot fields. Filing now uses backend state-machine auto triggers and idempotent payload comparison. Legacy `trigger_filing` and `filed_at` remain compatibility forced triggers. Bridge remains the ERP/JST adapter and mutation executor; MAIN decides business boundary and records filing traces/status. `cost_price` is the current effective internal cost, while `manual_cost_override` distinguishes business-side override from system prefill; `prefill_source`, `prefill_at`, `override_actor`, and `override_at` provide governance trace, and override state changes append a dedicated `cost_override_events` audit record. This remains a narrow task master-data and ERP filing boundary. Historical tasks are not silently recomputed by later rule changes; governed recalculation runs handle explicit refreshes.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `operator_id` | integer | 否 | Optional override for compatibility. Defaults to the current authenticated actor. |
| `product_name` | string | 否 | Clean product-name edit field. For new-product tasks this updates `tasks.product_name_snapshot` and is included in the next ERP filing payload. |
| `product_name_snapshot` | string | 否 | Compatibility alias for `product_name`. |
| `i_id` | string | 否 | Canonical Jushuitan product style/family i_id used by ERP filing. Prefer this over legacy category fields. |
| `product_i_id` | string | 否 | Compatibility alias for `i_id`. |
| `deadline_at` | string | 否 | Canonical task deadline. RFC3339 updates the deadline; explicit null or an empty string clears it. |
| `due_at` | string | 否 | Compatibility alias for `deadline_at`. |
| `category` | string | 否 | - |
| `category_id` | integer | 否 | - |
| `category_code` | string | 否 | - |
| `spec_text` | string | 否 | - |
| `material` | string | 否 | - |
| `size_text` | string | 否 | - |
| `design_requirement` | string | 否 | Editable demand text. For `original_product_development`, this is accepted as a compatibility alias and persisted to `change_request`; for `new_product_development` and `retouch_task`, it persists to `design_requirement`. |
| `change_request` | string | 否 | Editable original-product change request. For `new_product_development` and `retouch_task`, this is accepted as a compatibility alias of `design_requirement`. |
| `note` | string | 否 | Editable operation note. An explicit empty string clears the existing note. |
| `operation_note` | string | 否 | Compatibility alias for `note`. |
| `craft_text` | string | 否 | - |
| `width` | number | 否 | - |
| `height` | number | 否 | - |
| `area` | number | 否 | - |
| `quantity` | integer | 否 | - |
| `process` | string | 否 | - |
| `product_selection` | any | 否 | - |
| `cost_price` | number | 否 | Optional current effective cost. If `manual_cost_override=true`, this becomes the manual override value; otherwise the backend prefers system prefill when available. |
| `cost_rule_id` | integer | 否 | - |
| `cost_rule_name` | string | 否 | - |
| `cost_rule_source` | string | 否 | - |
| `manual_cost_override` | boolean | 否 | Business data flag only. It distinguishes user-entered override from system prefill and is not tied to auth/permissions. |
| `manual_cost_override_reason` | string | 否 | - |
| `trigger_filing` | boolean | 否 | Legacy compatibility switch. Prefer backend auto-policy; this flag forces one filing evaluation. |
| `filed_at` | string | 否 | Legacy compatibility trigger timestamp. Backend maps this to a forced filing evaluation source. |
| `priority` | enum(normal/high/drawing) | 否 | Task priority. When provided, updates `tasks.priority` without requiring other business-info fields. |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_id": 123,
    "demand_text": "string",
    "copy_text": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskDetail | 否 | Task supplemental demand information. Field names follow `domain.TaskDetail` json tags in `domain/task.go`. |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request payload |
| 403 | 见 `error.code` | 见 `deny_code` | `PERMISSION_DENIED` with task-action `deny_code` details when the actor is outside the allowed org scope. |
| 500 | 见 `error.code` | 见 `deny_code` | Internal error |
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/tasks/<id>/business-info \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/filing-status

### 简介
支持方法: GET。

- `GET`: Returns filing state-machine status, missing fields, and retry hints for frontend display.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "task_type": "original_product_development",
    "task_status": "Draft",
    "filing_status": "not_filed"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskFilingStatusView | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/filing-status \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/filing/retry

### 简介
支持方法: POST。

- `POST`: Forces one filing retry attempt using the current task payload snapshot. Requires `erp.manage`; the service also verifies the task's stable organization-ID scope.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `operator_id` | integer | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "task_type": "original_product_development",
    "task_status": "Draft",
    "filing_status": "not_filed"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskFilingStatusView | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | `PERMISSION_DENIED` with task-action `deny_code` details when the actor is outside the allowed org scope. |
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/filing/retry \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/references/replace

### 简介
支持方法: POST。

- `POST`: Atomically removes the selected task-level `old_ref_id` relation after verifying that `new_asset_id` is a completed reference upload already attached to the same task. The new file remains the current displayed reference and the replacement is recorded in task events. This operation never guesses which existing reference should be replaced. Completed and Archived tasks must be reopened first.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `old_ref_id` | string | 是 | - |
| `new_asset_id` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "old_ref_id": "string",
    "new_ref_id": "string",
    "new_asset_id": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 404 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/references/replace \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/detail

### 简介
支持方法: GET。

- `GET`: Returns the task aggregate produced by `task_aggregator.DetailService` fast path. Top-level `data` contains: `task`, nullable `task_detail`, `modules[]`, `events[]` (service caps recent events at 50), `reference_file_refs[]`, `sku_items[]`, and `asset_versions[]`, plus the flat V8 `design_sub_status`. For batch tasks, `sku_items[]` is present on this detail endpoint so frontend can render per-SKU tabs without a second read. Design upload versions preserve batch scope through `asset_versions[].scope_sku_code`, copied from upload-session `target_sku_code`. Rich snapshot sections such as full top-level `product_selection`, `matched_rule_governance`, `design_assets`, and `governance_audit_summary` are not returned by this endpoint in v1.21; use dedicated routes such as `/v1/tasks/{id}/asset-center/*` and `/v1/tasks/{id}/cost-overrides` for those read models. Retired workflow snapshots are not returned. Read access requires `task.view` and its stable organization scope; every mutation is independently governed by its explicit capability, task state, and `allowed_actions`.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / 主流程读全量可见。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task": {
      "id": "...",
      "task_no": "...",
      "task_type": "...",
      "task_status": "...",
      "workflow_revision": "...",
      "allowed_actions": "..."
    },
    "task_detail": {},
    "modules": [
      "..."
    ],
    "events": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskAggregateDetailV2 | 否 | V1.1-A1 fast-path task aggregate detail. Batch tasks include `sku_items`; design uploads include `asset_versions` with `scope_sku_code` for per-SKU grouping. |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/detail \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/cost-overrides

### 简介
支持方法: GET。

- `GET`: Returns the dedicated read-only cost override audit timeline for one task. The timeline records previous estimated cost, override cost, matched rule/version, operator, time, and release events. General task events remain available from the task timeline.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_id": 123,
    "events": [
      "..."
    ],
    "governance_audit_summary": {}
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskCostOverrideAuditTimeline | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/cost-overrides \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/assign

### 简介
支持方法: POST。

- `POST`: Assigns an active Designer to a `PendingAssign` task or reassigns an `InProgress` task. Authorization requires explicit `task.assign` for first assignment or `task.reassign` for reassignment. First assignment and ordinary management reassignment are intersected with the task's stable organization-ID scope. The explicitly assigned current designer/handler may also delegate an `InProgress` task when their active `task.reassign` grant allows the task type; this narrow relationship does not authorize unassigned pool work. Legacy roles and department/team names never grant access. The action is exposed to clients as `task.assign` in the task's `allowed_actions`. `PendingAudit`, `Completed`, `Archived`, `Cancelled`, and `Blocked` are rejected.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `designer_id` | integer | 否 | Designer or customization-operator user id (same field for both lanes). Regular tasks expect an active `Designer` target; customization tasks in `PendingCustomizationProduction` expect an active `CustomizationOperator` target. Omit or send null on a single-task reassign to clear the assignee and return an InProgress task to PendingAssign. |
| `assigned_by` | integer | 否 | Optional override for compatibility. Defaults to the current authenticated actor. |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "task_no": "string",
    "task_type": "original_product_development",
    "task_status": "Draft",
    "workflow_revision": 123,
    "allowed_actions": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | Task | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | `PERMISSION_DENIED` when the exact assign/reassign capability is missing, or when neither stable organization-ID scope nor the current-assignee delegation rule matches. |
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |
| 409 | 见 `error.code` | 见 `deny_code` | Task state or workflow revision conflict |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/assign \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/batch/assign

### 简介
支持方法: POST。

- `POST`: Batch assign tasks to designer

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "batch_request_id": "string",
    "total": 123,
    "succeeded": 123,
    "failed": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | BatchTaskActionResult | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/batch/assign \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/batch/remind

### 简介
支持方法: POST。

- `POST`: Batch remind task handlers

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "batch_request_id": "string",
    "total": 123,
    "succeeded": 123,
    "failed": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | BatchTaskActionResult | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/batch/remind \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/assets

### 简介
支持方法: GET。

- `GET`: Task-scoped compatibility read used only to resolve staged uploads and derived previews. Current business resources are read from `/v1/tasks/{id}/resource-bundle`.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "task_id": "...",
      "asset_no": "...",
      "source_asset_id": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<DesignAsset> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/assets \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/reference-assets/batch-download

### 简介
支持方法: POST。

- `POST`: Return a task-scoped direct-download manifest that aggregates all reference images visible on task detail: - formalized reference assets under task asset center - legacy reference_file_refs persisted on task detail or sku_items The backend does not build ZIP packages; frontend should use JSZip.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | TaskReferenceBatchDownloadRequest | 视接口 | Reserved for future filters. Send `{}` for now. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "success_count": 123,
    "failure_count": 123,
    "total_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskReferenceBatchDownloadManifest | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |
| 500 | 见 `error.code` | 见 `deny_code` | Internal error while building manifest |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/reference-assets/batch-download \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/task-board/overview

### 简介
支持方法: GET。

- `GET`: Returns an uncached, database-aggregated snapshot for the main operations dashboard. All counts use the globally visible main task-flow scope. Calendar-day and current-week boundaries use `Asia/Shanghai`. Completion counts and duration prefer the explicit `task.closed` event; completed records without that event use `updated_at` only as an explicitly measured fallback. The response always contains seven trend days and all five mutually exclusive status buckets.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "generated_at": "2026-04-25T10:30:41Z",
    "time_zone": "Asia/Shanghai",
    "period_start": "2026-04-25T10:30:41Z",
    "period_end": "2026-04-25T10:30:41Z",
    "health_status": "ok",
    "counts": {
      "total_tasks": "...",
      "active_tasks": "...",
      "design_pending": "...",
      "pending_audit": "...",
      "handover": "...",
      "customization_in_progress": "..."
    }
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | TaskOperationalOverview | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Caller lacks `task.view` or is outside the effective task scope |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/task-board/overview \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/task-board/design-department

### 简介
支持方法: GET。

- `GET`: Returns a filterable, database-aggregated dashboard scoped to the authenticated department administrator's stable department ID. Ordinary members and cross-department callers are rejected. Task counts are distinct tasks; design-file counts include uploaded source and delivery files but exclude references, previews and thumbnails. Calendar filters use Asia/Shanghai boundaries and accept at most 366 days.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `start_date` | query | string | 否 | Inclusive Beijing date; defaults to 29 days before today. |
| `end_date` | query | string | 否 | Inclusive Beijing date; defaults to today. |
| `date_basis` | query | enum(created/completed/deadline) | 否 | - |
| `granularity` | query | enum(day/week/month) | 否 | - |
| `designer_ids` | query | string | 否 | Comma-separated department user IDs. |
| `team_ids` | query | string | 否 | Comma-separated stable team IDs. |
| `task_types` | query | string | 否 | Comma-separated task types. |
| `statuses` | query | string | 否 | Comma-separated task statuses. |
| `priorities` | query | string | 否 | Comma-separated priorities. |
| `business_lanes` | query | string | 否 | Comma-separated business lanes. |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "generated_at": "2026-04-25T10:30:41Z",
    "time_zone": "Asia/Shanghai",
    "department_id": 123,
    "department_name": "string",
    "period_start": "2026-04-25T10:30:41Z",
    "period_end": "2026-04-25T10:30:41Z"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | DesignDepartmentDashboard | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid filter or date range |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Caller is not a department administrator with report.view |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/task-board/design-department \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/integration/asset-sync/finalized/manifest

### 简介
支持方法: GET。

- `GET`: Returns a deterministic snapshot of current finalized resource-group revisions using the same eligibility and image filtering as production Excel packaging. It never exposes draft-only or superseded revisions. `manifest_id` and the response `ETag` hash canonical snapshot content and exclude `generated_at`; clients should send `If-None-Match` on later polls. Objects that are missing in OSS remain in the manifest as current database facts and are reported by the download-ticket endpoint. Request `schema_version=2` to also receive explicitly waived finalized groups with empty items and independent `default_styles`, including completed planning SKU slots and supported non-image files.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `schema_version` | query | enum(1/2) | 否 | - |
| `If-None-Match` | header | string | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "schema_version": 1,
    "manifest_id": "string",
    "generated_at": "2026-04-25T10:30:41Z",
    "group_count": 123,
    "item_count": 123,
    "object_count": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | FinalizedSyncManifest | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid dedicated machine token |
| 500 | 见 `error.code` | 见 `deny_code` | Manifest query or construction failed |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/integration/asset-sync/finalized/manifest \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/asset-sync/finalized/download-tickets

### 简介
支持方法: POST。

- `POST`: Revalidates that every requested task asset still belongs to a current eligible finalized revision or is a currently effective default style, performs OSS HEAD/Stat, and returns one ordered result per distinct requested ID. Valid batch requests return HTTP 200 even when individual objects are missing, mismatched, stale, or temporarily unavailable. Only `ready` results contain download URLs; file bytes are served directly by OSS rather than proxied by this API.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `task_asset_ids` | array<integer> | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "results": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | FinalizedDownloadTicketData | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid JSON or task_asset_ids count/value |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid dedicated machine token |
| 500 | 见 `error.code` | 见 `deny_code` | Current-finalized database query failed |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/asset-sync/finalized/download-tickets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/integration/asset-sync/external-current/manifest

### 简介
支持方法: GET。

- `GET`: Returns OSS-ready current external source files under configured export roots plus explicit tombstones for paths that left the source. This contract is independent from finalized task revisions and must not be interpreted as business approval. `relative_path` maps into the local library mirror; `source_modified_at`, size and ticket fingerprints make same-path replacements detectable. The weak ETag contains the semantic manifest hash and excludes `generated_at`.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `If-None-Match` | header | string | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "schema_version": 1,
    "manifest_id": "string",
    "generated_at": "2026-04-25T10:30:41Z",
    "item_count": 123,
    "active_count": 123,
    "deleted_count": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ExternalCurrentManifest | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid dedicated machine token |
| 500 | 见 `error.code` | 见 `deny_code` | External-current query or manifest construction failed |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/integration/asset-sync/external-current/manifest \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/integration/asset-sync/external-current/head

### 简介
支持方法: GET。

- `GET`: Call immediately before a full-manifest bootstrap, then consume changes from the returned cursor after the manifest is durably applied. This ordering prevents the normal snapshot/feed handoff gap; periodic full-manifest reconciliation remains authoritative.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "schema_version": 1,
    "cursor": "string",
    "observed_at": "2026-04-25T10:30:41Z"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ExternalCurrentSyncHead | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid dedicated machine token |
| 500 | 见 `error.code` | 见 `deny_code` | External-current head query failed |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/integration/asset-sync/external-current/head \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/integration/asset-sync/external-current/changes

### 简介
支持方法: GET。

- `GET`: Returns active additions/replacements and explicit tombstones ordered by `(external_asset_records.updated_at, id)`. Replaying the same opaque cursor replays the same visible batch, so clients must persist `next_cursor` only after catalog changes and all ready tickets are durably applied. `has_more=true` means immediately request the next page. This timestamp cursor is a low-latency path, not an absolute database change log: rare same-timestamp lower-ID updates or database-clock anomalies are recovered by the mandatory five-minute complete-manifest reconciliation.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `cursor` | query | string | 否 | Opaque cursor from head or a prior successful changes response; empty starts at epoch. |
| `limit` | query | integer | 否 | - |
| `wait_seconds` | query | integer | 否 | Long-poll duration when no eligible change is available. |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "schema_version": 1,
    "cursor": "string",
    "next_cursor": "string",
    "has_more": true,
    "generated_at": "2026-04-25T10:30:41Z",
    "items": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ExternalCurrentSyncChanges | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid cursor |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid dedicated machine token |
| 500 | 见 `error.code` | 见 `deny_code` | External-current change query failed |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/integration/asset-sync/external-current/changes \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/asset-sync/external-current/download-tickets

### 简介
支持方法: POST。

- `POST`: Returns one ordered status per distinct external asset ID. Only records that remain indexed, OSS-ready and inside configured export roots can be ready. Tombstones and superseded records return not_current. File bytes are downloaded directly from OSS.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `external_asset_ids` | array<integer> | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "results": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ExternalCurrentDownloadTicketData | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid JSON or external_asset_ids count/value |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid dedicated machine token |
| 500 | 见 `error.code` | 见 `deny_code` | Current external query failed |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/asset-sync/external-current/download-tickets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/integration/external-assets/events

### 简介
支持方法: POST。

- `POST`: Dedicated machine-to-machine entry for the NAS watcher. The backend validates every path against configured NAS event roots, applies upsert/delete transitions idempotently by external origin identity and source fingerprint, queues required originals for OSS, and wakes the upload worker immediately. Duplicate `event_id` values inside one batch are ignored. Periodic full reconciliation remains the recovery path for missed filesystem events.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `agent_id` | string | 是 | - |
| `events` | array<ExternalAssetFilesystemEvent> | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "received": 123,
    "applied": 123,
    "duplicates": 123,
    "upserted": 123,
    "deleted": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ExternalAssetFilesystemEventResult | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid batch, event type, file metadata, mount, or origin root |
| 401 | 见 `error.code` | 见 `deny_code` | Missing or invalid dedicated machine token |
| 409 | 见 `error.code` | 见 `deny_code` | External asset synchronization is disabled |
| 500 | 见 `error.code` | 见 `deny_code` | Event application or OSS queueing failed |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/integration/external-assets/events \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/{id}/events

### 简介
支持方法: GET。

- `GET`: List task events

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "task_id": "...",
      "sequence": "...",
      "event_type": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<TaskEvent> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Task not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/<id>/events \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/code-rules

### 简介
支持方法: GET。

- `GET`: List code rules

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "rule_type": "...",
      "rule_name": "...",
      "prefix": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<CodeRule> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | UNAUTHENTICATED | - | 未登录、token 缺失或 token 过期。 |
| 403 | PERMISSION_DENIED | 见接口返回 | 角色、组织范围、字段级授权或流程状态不允许。 |
| 404 | NOT_FOUND | - | 资源不存在或当前用户不可见。 |
| 409 | CONFLICT | 见接口返回 | 状态竞态、重复操作或版本冲突。 |
| 422 | VALIDATION_ERROR | - | 请求参数或业务字段校验失败。 |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/code-rules \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/code-rules/{id}/preview

### 简介
支持方法: GET。

- `GET`: Preview generated code

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "rule_id": 123,
    "preview": "string",
    "is_preview": true
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | CodePreview | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/code-rules/<id>/preview \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/modules/{module_key}/claim

### 简介
支持方法: POST。

- `POST`: Requires `task.upload_source` for design-side modules or `task.audit` for the audit module; the service validates stable task scope and current state. Audit claims lock PendingAudit tasks, accept legacy pending or pending_claim modules and reject competing claims or pending handovers with 409. Repeating a claim by its owner is idempotent. Reload the workflow revision after claiming.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `module_key` | path | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `见 OpenAPI responses`

无 JSON 响应体或响应体由文件流承载。

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 4XX | 见 `error.code` | 见 `deny_code` | Module action denied |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/modules/<module_key>/claim \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/modules/{module_key}/actions/{action}

### 简介
支持方法: POST。

- `POST`: This endpoint only accepts `submit` for the current customization or retouch internal node. The caller must be the current module handler and have `task.upload_source` in the task's stable organization scope. Customization submission marks the internal job `ready_for_submit` without advancing the main task; only `/submit-design` can enter `PendingAudit`.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |
| `module_key` | path | string | 是 | - |
| `action` | path | enum(submit) | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `见 OpenAPI responses`

无 JSON 响应体或响应体由文件流承载。

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | Missing effective capability or outside the stable task scope |
| 409 | 见 `error.code` | 见 `deny_code` | Module, task, or customization readiness state changed |
| 4XX | 见 `error.code` | 见 `deny_code` | Module action denied |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/modules/<module_key>/actions/<action> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/restore

### 简介
支持方法: POST。

- `POST`: Requires task.terminate in task scope. For ordinary termination, only the recorded operator may restore. For forced termination, the scoped terminate grant must come from a super administrator or department administrator role. A valid cancellation record and complete task resource groups are required. Archived tasks are eligible only when every current module proves the same termination and has not been since restored. Tasks archived after completion are ineligible. The task detail advertises task.restore when its state, termination record and viewer allow the action. Restores design for an eligible assigned designer or returns the task to PendingAssign. Reason is audited.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `reason` | string | 是 | - |
| `expected_workflow_revision` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_status": "PendingAssign",
    "workflow_revision": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/restore \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/{id}/cancel

### 简介
支持方法: POST。

- `POST`: Requires task.terminate in scope. Only the recorded creator or a super/department administrator whose administrator grant covers this task can terminate it. Completed, Archived and Cancelled tasks cannot be terminated. For started work a first creator request returns 409 task_creator_confirmation_required. The creator confirms with confirm_started, expected_workflow_revision, expected_status and expected_handler_id, keeping force false. This records ordinary termination. Other eligible administrators receive 409 task_already_claimed and may retry with force true. Force is reserved for these administrator grants. Stale expectations return a state conflict and require reloading. Files, SKUs and history are retained.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `reason` | string | 是 | - |
| `force` | boolean | 否 | Administrator override only. |
| `confirm_started` | boolean | 否 | Explicit creator confirmation. Mutually exclusive with force. |
| `expected_workflow_revision` | integer | 否 | - |
| `expected_status` | string | 否 | Task status shown before confirmation. |
| `expected_handler_id` | integer | 否 | Current handler shown before confirmation. Use zero when unassigned. |

### 响应体 schema
成功响应: `见 OpenAPI responses`

无 JSON 响应体或响应体由文件流承载。

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 409 | 见 `error.code` | 见 `deny_code` | 错误响应。 |
| 4XX | 见 `error.code` | 见 `deny_code` | Cancel denied |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/<id>/cancel \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/tasks/excel-assist/template.xlsx

### 简介
支持方法: GET。

- `GET`: Downloads the Excel assist workbook for creating one task at a time with `mode=single`. `task_type=new_product_development` columns: `产品款式编码`, `产品名称`, `设计要求` (required); optional `规格尺寸`, `材质`, `材质备注`, `备注`. `task_type=original_product_development` columns: `SKU编码`, `修改要求` (required); optional `规格尺寸`, `备注`. Product name and category are enriched from ERP during `parse-excel`, not collected in the template. The workbook has no sample data rows; `parse-excel` rejects more than one non-empty data row.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `task_type` | query | enum(new_product_development/original_product_development) | 是 | - |
| `mode` | query | enum(single) | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`

```json
"string"
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | string | 视接口 | OpenAPI 声明的整体对象。 |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid task_type or mode |
| 401 | 见 `error.code` | 见 `deny_code` | Authentication required |
| 403 | 见 `error.code` | 见 `deny_code` | Permission denied |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/tasks/excel-assist/template.xlsx \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/tasks/excel-assist/parse-excel

### 简介
支持方法: POST。

- `POST`: Parses a single-task Excel assist upload into a `draft` plus row-level `violations`. Does not create tasks. `mode` must be `single`. For `new_product_development`, required columns: `产品款式编码`, `产品名称`, `设计要求`. For `original_product_development`, required: `SKU编码`, `修改要求`; optional `规格尺寸`, `备注`. Parsed `sku_code` values are resolved through ERP product search; unknown SKU returns `product_not_found`. More than one non-empty data row returns `multiple_rows_not_allowed`. Invalid quantity returns `invalid_quantity`. Parsed `product_i_id` values for new-product development are validated against ERP i_id options when configured.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `multipart/form-data`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `task_type` | enum(new_product_development/original_product_development) | 是 | - |
| `mode` | enum(single) | 是 | - |
| `file` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "task_type": "new_product_development",
    "mode": "single",
    "draft": {
      "product_i_id": "...",
      "product_name": "...",
      "design_requirement": "...",
      "sku_code": "..."
    },
    "violations": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | ExcelAssistParseResult | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid upload or parse error |
| 401 | 见 `error.code` | 见 `deny_code` | Authentication required |
| 403 | 见 `error.code` | 见 `deny_code` | Permission denied |
| 413 | 见 `error.code` | 见 `deny_code` | File too large |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/tasks/excel-assist/parse-excel \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@example.xlsx"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/analytics/mcp

### 简介
支持方法: GET, POST。

- `GET`: The current Analytics MCP transport is stateless POST-only; GET returns 405 as permitted by Streamable HTTP when no server message stream is offered.
- `POST`: Authenticated Streamable HTTP JSON-RPC endpoint using MCP protocol 2025-11-25. Supports initialize, ping, tools/list and tools/call. The deterministic tool registry exposes list_metrics, describe_metric, query_metric, query_timeseries, query_distribution and trace_entity. Tool arguments never accept SQL. Every query applies the caller's current report/task permissions, stable organization scope, Beijing date bounds, row limits and normal workflow trace audit logging.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

##### 响应体 schema
成功响应: `见 OpenAPI responses`

无 JSON 响应体或响应体由文件流承载。

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 405 | 见 `error.code` | 见 `deny_code` | SSE listener is not offered |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/analytics/mcp \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `MCP-Protocol-Version` | header | enum(2025-11-25) | 否 | - |
| `Mcp-Session-Id` | header | string | 否 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `jsonrpc` | enum(2.0) | 是 | - |
| `id` | any | 否 | - |
| `method` | enum(initialize/ping/tools/list/tools/call/notifications/initialized) | 是 | - |
| `params` | object | 否 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | object | 视接口 | OpenAPI 声明的整体对象。 |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid JSON-RPC request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | 错误响应。 |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/analytics/mcp \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/ai/chat/config

### 简介
支持方法: GET。

- `GET`: Get the current data-assistant capability contract

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "enabled": true,
    "hybrid_search_enabled": true,
    "max_input_chars": 123,
    "retention_days": 123,
    "max_concurrent_user": 123,
    "can_review_all": true
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AIChatConfig | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Missing report.view |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/ai/chat/config \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/ai/chat/conversations

### 简介
支持方法: GET, POST。

- `GET`: List the caller's active conversations
- `POST`: Create an owner-scoped conversation retained for 90 days

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "total": 123,
    "page": 123,
    "page_size": 123,
    "total_pages": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AIConversationList | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Missing report.view |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/ai/chat/conversations \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `title` | string | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": "string",
    "owner_user_id": 123,
    "title": "string",
    "status": "active",
    "lock_version": 123,
    "expires_at": "2026-04-25T10:30:41Z"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AIConversation | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | Missing report.view |
| 503 | 见 `error.code` | 见 `deny_code` | Data assistant disabled |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/ai/chat/conversations \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/ai/chat/conversations/{conversation_id}

### 简介
支持方法: GET, DELETE。

- `GET`: Read one owner-scoped conversation and its evidence citations
- `DELETE`: Hide a conversation immediately and hard-delete its body within 24 hours

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- `DELETE` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `conversation_id` | path | string | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": "string",
    "owner_user_id": 123,
    "title": "string",
    "status": "active",
    "lock_version": 123,
    "expires_at": "2026-04-25T10:30:41Z"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AIConversation | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Not found or not owned by caller |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/ai/chat/conversations/<conversation_id> \
  -H "Authorization: Bearer $TOKEN"
```

#### DELETE 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `conversation_id` | path | string | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `204`

无 JSON 响应体或响应体由文件流承载。

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 404 | 见 `error.code` | 见 `deny_code` | Not found or not owned by caller |

##### curl 示例
```bash
curl -X DELETE https://api.example.com/v1/ai/chat/conversations/<conversation_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/ai/chat/conversations/{conversation_id}/messages:stream

### 简介
支持方法: POST。

- `POST`: Emits `meta`, `status`, `retrieval`, `delta`, `done`, and `error` SSE events with a heartbeat at least every 15 seconds. The client_message_id is an idempotency key within the conversation. Cancellation persists any partial answer as cancelled.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `conversation_id` | path | string | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `client_message_id` | string | 是 | - |
| `content` | string | 是 | - |

### 响应体 schema
成功响应: `200 text/event-stream`

```json
"string"
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | string | 视接口 | OpenAPI 声明的整体对象。 |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 409 | 见 `error.code` | 见 `deny_code` | Identical client message is still streaming |
| 429 | 见 `error.code` | 见 `deny_code` | Global or per-user stream concurrency limit reached |
| 503 | 见 `error.code` | 见 `deny_code` | Provider |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/ai/chat/conversations/<conversation_id>/messages:stream \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/ai/chat/admin/conversations

### 简介
支持方法: GET。

- `GET`: List conversation metadata across users

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `owner_user_id` | query | integer | 否 | - |
| `status` | query | enum(active/deleted) | 否 | - |
| `from` | query | string | 否 | - |
| `to` | query | string | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "total": 123,
    "page": 123,
    "page_size": 123,
    "total_pages": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AIConversationList | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | Only a protected SuperAdmin may review all conversations |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/ai/chat/admin/conversations \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/ai/chat/admin/conversations/{conversation_id}

### 简介
支持方法: GET。

- `GET`: Review one cross-user conversation and write a metadata-only audit event

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `conversation_id` | path | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": "string",
    "owner_user_id": 123,
    "title": "string",
    "status": "active",
    "lock_version": 123,
    "expires_at": "2026-04-25T10:30:41Z"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AIConversation | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | Only a protected SuperAdmin may review all conversations |
| 404 | 见 `error.code` | 见 `deny_code` | Conversation not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/ai/chat/admin/conversations/<conversation_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/events

### 简介
支持方法: GET。

- `GET`: Returns the asset-workbench audit timeline, including upload, whole-work file move/delete, repricing, quality import, settlement, and settings changes. List responses omit large before/after snapshots and include the operator username and display name.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `view` | query | enum(deletions) | 否 | Restrict to work voids and file deletions and return their trace details. |
| `date` | query | string | 否 | Filter by the Beijing calendar day of the audit log, before pagination. |
| `before_id` | query | integer | 否 | Only return events older than this event ID in descending ID order. |
| `event_type` | query | string | 否 | - |
| `entity_type` | query | string | 否 | - |
| `entity_id` | query | integer | 否 | - |
| `actor_user_id` | query | integer | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "event_type": "...",
      "entity_type": "...",
      "reason": "...",
      "created_at": "..."
    }
  ],
  "pagination": {
    "page": 123,
    "page_size": 123,
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 是 | - |
| `pagination` | PaginationMeta | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid view |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/events \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/notifications

### 简介
支持方法: GET。

- `GET`: Returns only notification types prefixed with `asset_workbench_`. Main-operations task notifications are never returned by this route.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `is_read` | query | boolean | 否 | - |
| `limit` | query | integer | 否 | - |
| `cursor` | query | string | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "notification_type": "...",
      "payload": "...",
      "is_read": "..."
    }
  ],
  "next_cursor": "string"
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<Notification> | 否 | - |
| `next_cursor` | string | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Asset-workbench membership or role required |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/notifications \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/notifications/{id}/read

### 简介
支持方法: POST。

- `POST`: Only the owner may update the row, and the notification type must belong to the `asset_workbench_` scope.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `204`

无 JSON 响应体或响应体由文件流承载。

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Not the notification owner |
| 404 | 见 `error.code` | 见 `deny_code` | Notification does not exist in the asset-workbench scope |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/notifications/<id>/read \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/notifications/read-all

### 简介
支持方法: POST。

- `POST`: Updates only the authenticated user's unread `asset_workbench_*` notifications.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `204`

无 JSON 响应体或响应体由文件流承载。

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Asset-workbench membership or role required |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/notifications/read-all \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/notifications/unread-count

### 简介
支持方法: GET。

- `GET`: Counts only the authenticated user's unread `asset_workbench_*` notifications.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "unread_count": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Asset-workbench membership or role required |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/notifications/unread-count \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/notifications/broadcast

### 简介
支持方法: POST。

- `POST`: Creates persistent `system_broadcast` notifications for active recipients. Selected-user and full-system broadcasts require the explicit high-risk `system.manage` capability. Legacy role names do not grant this operation.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `audience` | enum(all/users) | 是 | - |
| `user_ids` | array<integer> | 否 | Required when `audience = users`. |
| `title` | string | 是 | - |
| `content` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "notification_count": 123,
    "recipient_count": 123,
    "recipient_ids": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid audience, content, or inactive recipient |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Actor is not allowed to broadcast to the requested audience |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/notifications/broadcast \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/entry

### 简介
支持方法: GET。

- `GET`: Returns not_member, pending, disabled, merged, or ready with inline bootstrap. This route is intentionally outside the active-membership gate.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "state": "ready",
    "message": "string",
    "access": {
      "membership_status": "...",
      "is_enabled": "...",
      "is_admin_shell": "...",
      "asset_roles": "..."
    },
    "bootstrap": {}
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/entry \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/batch-jobs

### 简介
支持方法: GET。

- `GET`: Manager-only task center for long-running asset workbench operations, including recursive client-material publish/disable/remove jobs.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `status` | query | enum(queued/running/succeeded/failed/cancelled) | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "total": 123,
    "page": 123,
    "size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/batch-jobs \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/batch-jobs/{job_id}

### 简介
支持方法: GET。

- `GET`: Get one asset workbench batch job

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `job_id` | path | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "job_id": "string",
    "job_type": "client_material_batch_update",
    "status": "queued"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/batch-jobs/<job_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/register

### 简介
支持方法: POST。

- `POST`: Creates the account, submitter role, session, complete pending-grade profile and active workbench membership atomically after validation. Worker type is mirrored to the user's employment type; registration automatically opens submitter access, while HR/settlement administrators assign the job grade for pricing. Identity-card terminal x is normalized to X.

### 鉴权与 RBAC
- 本节为公开资源接口，不需要 Bearer token。
- `POST` 允许角色: 公开。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `account` | string | 是 | - |
| `name` | string | 是 | - |
| `phone` | string | 是 | - |
| `email` | string | 否 | - |
| `password` | string | 是 | Must contain an ASCII letter and a digit. |
| `worker_type` | enum(fulltime/parttime) | 是 | - |
| `province` | string | 是 | - |
| `city` | string | 是 | - |
| `id_card` | string | 是 | - |
| `gender` | enum(female/male) | 是 | - |
| `alipay_account` | string | 是 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "auth": {},
    "profile": {
      "id": "...",
      "user_id": "...",
      "worker_type": "...",
      "job_grade": "...",
      "real_name": "...",
      "province": "..."
    }
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetWorkbenchRegisterResponse | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid registration data |
| 409 | 见 `error.code` | 见 `deny_code` | Account, phone or identity-card number already belongs to an existing user or workbench profile; registration is rolled back. |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/register \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/access/request

### 简介
支持方法: POST。

- `POST`: Request asset workbench access

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: 已登录 / scope-aware。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `identity_type` | enum(staff/external/contractor) | 否 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "app_code": "string",
    "user_id": 123,
    "status": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/access/request \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/access/open

### 简介
支持方法: POST。

- `POST`: AssetManager may first-open submitter-only access; SuperAdmin is required for restore or management roles.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `user_id` | integer | 是 | - |
| `roles` | array<enum(AssetSubmitter/AssetManager/AssetTemplateAdmin/AssetSettlement)> | 否 | - |
| `identity_type` | enum(staff/external/contractor) | 否 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "app_code": "string",
    "user_id": 123,
    "status": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/access/open \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/access/disable

### 简介
支持方法: POST。

- `POST`: Disable asset workbench access

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `user_id` | integer | 是 | - |
| `reason` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "app_code": "string",
    "user_id": 123,
    "status": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/access/disable \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/profile

### 简介
支持方法: PATCH。

- `PATCH`: Updates the authenticated user's own contact, identity and payment profile. Worker grade and employment governance fields remain server-controlled.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetSubmitter, AssetManager, AssetTemplateAdmin, AssetSettlement, HRAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `worker_type` | enum(fulltime/parttime) | 否 | Accepted for existing clients but ignored; only authorized HR/settlement administrators may change an existing profile's worker type. |
| `real_name` | string | 是 | - |
| `phone` | string | 是 | - |
| `province` | string | 是 | - |
| `city` | string | 是 | - |
| `id_card` | string | 是 | - |
| `gender` | enum(female/male) | 是 | - |
| `alipay_account` | string | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "user_id": 123,
    "worker_type": "fulltime",
    "job_grade": "string",
    "real_name": "string",
    "province": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetWorkbenchProfile | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid profile data |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Phone or identity-card number is already owned by another workbench profile; no existing profile is changed. |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/profile \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/profiles

### 简介
支持方法: GET。

- `GET`: Lists workbench profiles for HR and settlement management. Phone, ID card and Alipay values are masked; use the single-profile endpoint to view an authorized full record with an audit event.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: HRAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | - |
| `worker_type` | query | enum(fulltime/parttime) | 否 | - |
| `job_grade` | query | string | 否 | - |
| `status` | query | enum(pending/active/suspended) | 否 | - |
| `user_id` | query | integer | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "user_id": "...",
      "worker_type": "...",
      "job_grade": "...",
      "real_name": "...",
      "province": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<AssetWorkbenchProfile> | 否 | - |
| `pagination` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/profiles \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/profiles/{user_id}

### 简介
支持方法: GET, PATCH。

- `GET`: Returns full phone, ID card and Alipay fields to HR, settlement or SuperAdmin roles. Every successful read appends a profile PII access audit event without copying sensitive values into the event snapshot.
- `PATCH`: Updates HR-governed grade fields and personal contact, identity and payment fields for one workbench user.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: HRAdmin, AssetSettlement, SuperAdmin。
- `PATCH` 允许角色: HRAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `user_id` | path | integer | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "user_id": 123,
    "worker_type": "fulltime",
    "job_grade": "string",
    "real_name": "string",
    "province": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetWorkbenchProfile | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Profile not found |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/profiles/<user_id> \
  -H "Authorization: Bearer $TOKEN"
```

#### PATCH 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `user_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `personnel_no` | string | 否 | Optional payroll identifier. Empty string clears it and omission preserves it. |
| `worker_type` | enum(fulltime/parttime) | 否 | - |
| `job_grade` | string | 否 | - |
| `real_name` | string | 否 | - |
| `phone` | string | 否 | - |
| `province` | string | 否 | - |
| `city` | string | 否 | - |
| `id_card` | string | 否 | - |
| `gender` | enum(/female/male) | 否 | - |
| `alipay_account` | string | 否 | - |
| `onboarded_at` | string | 否 | - |
| `grade_hidden` | boolean | 否 | - |
| `status` | enum(pending/active/suspended) | 否 | - |
| `reason` | string | 否 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "user_id": 123,
    "worker_type": "fulltime",
    "job_grade": "string",
    "real_name": "string",
    "province": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | AssetWorkbenchProfile | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid profile data |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Profile not found |
| 409 | 见 `error.code` | 见 `deny_code` | Phone or identity-card number is already owned by another workbench profile; no existing profile is changed. |

##### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/profiles/<user_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/members

### 简介
支持方法: GET。

- `GET`: Returns workbench memberships and active users with effective asset_workbench.use grants, even before their first login. Explicit disabled/merged membership states take precedence. Roles come from the same auth assignments and organization policies as main-ops, never legacy user_roles.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | - |
| `identity` | query | enum(admin/normal) | 否 | - |
| `status` | query | enum(pending/active/disabled/merged) | 否 | - |
| `user_id` | query | integer | 否 | Exact workbench member ID. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "user_id": "...",
      "username": "...",
      "display_name": "...",
      "real_name": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/members \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/members/{user_id}/identity

### 简介
支持方法: PATCH。

- `PATCH`: Deprecated. Returns 410. Use PATCH /v1/asset-workbench/members/{user_id}/roles.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `user_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `identity` | enum(admin/normal) | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `见 OpenAPI responses`

无 JSON 响应体或响应体由文件流承载。

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 410 | 见 `error.code` | 见 `deny_code` | Deprecated endpoint |
| 400 | 见 `error.code` | 见 `deny_code` | Invalid identity |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/members/<user_id>/identity \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/members/{user_id}/roles

### 简介
支持方法: PATCH。

- `PATCH`: SuperAdmin-only endpoint. Updates only the four workbench-owned direct auth assignments and the shared policy revision atomically with the identity audit. Preserves other applications' roles, custom grants, and existing selected-org scopes. Inherited organization roles must be edited at their policy source. A stale expected_policy_revision returns 409 without changes.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `user_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `roles` | array<enum(AssetSubmitter/AssetManager/AssetTemplateAdmin/AssetSettlement)> | 是 | - |
| `reason` | string | 否 | - |
| `expected_policy_revision` | integer | 是 | Shared policy_revision from the member list. A stale revision is rejected without changes. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "user_id": 123,
    "username": "string",
    "display_name": "string",
    "real_name": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Membership is not active |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/members/<user_id>/roles \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/accounts/merge/preview

### 简介
支持方法: POST。

- `POST`: Preview asset workbench account merge

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `source_user_id` | integer | 是 | - |
| `canonical_user_id` | integer | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "source_user_id": 123,
    "canonical_user_id": 123,
    "conflicts": {},
    "counts": {}
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/accounts/merge/preview \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/accounts/merge

### 简介
支持方法: POST。

- `POST`: Rewrites workbench ownership to canonical user. paid_to_user_id and payout_snapshot_json are never rewritten.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `source_user_id` | integer | 是 | - |
| `canonical_user_id` | integer | 是 | - |
| `profile_choices` | object | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "source_user_id": 123,
    "canonical_user_id": 123,
    "conflicts": {},
    "counts": {}
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Missing conflict choices |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Merge conflict |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/accounts/merge \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/personnel-suggestions

### 简介
支持方法: GET。

- `GET`: Matches names, accounts, personnel numbers, user IDs, pinyin, and initials. Each scope uses the permissions and records of its own workflow. Upload owners require site-wide ledger access, payees require HR or settlement access, members require member-management access, main accounts require SuperAdmin, and audit actors require site-wide workbench audit access. Results contain only selection and display fields.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: HRAdmin, AssetManager, AssetSettlement, AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `scope` | query | enum(upload_owner/payee/member/main_account/audit_actor) | 是 | - |
| `q` | query | string | 否 | - |
| `status` | query | enum(pending/active/disabled/merged) | 否 | Optional membership status filter for the member scope. |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid scope or query |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden for the requested scope |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/personnel-suggestions \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/people-lookup

### 简介
支持方法: GET。

- `GET`: Name-based lookup for opening workbench access and member selectors. Returns masked, non-PII workbench member summaries.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "user_id": "...",
      "username": "...",
      "display_name": "...",
      "real_name": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/people-lookup \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/groups/{group_id}/members

### 简介
支持方法: GET。

- `GET`: List asset workbench group members

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `group_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "group_id": "...",
      "user_id": "...",
      "username": "...",
      "display_name": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/groups/<group_id>/members \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/difficulty-classes

### 简介
支持方法: GET, POST。

- `GET`: List enabled asset workbench difficulty classes
- `POST`: Create asset workbench difficulty class

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetTemplateAdmin, AssetSettlement, HRAdmin, SuperAdmin。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "code": "...",
      "name": "...",
      "description": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/difficulty-classes \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `code` | string | 是 | Stable pricing code used by rules and historical snapshots. |
| `name` | string | 是 | - |
| `description` | string | 否 | - |
| `enabled` | boolean | 否 | - |
| `sort_order` | integer | 否 | - |
| `difficulty_coefficient` | number | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "code": "string",
    "name": "string",
    "description": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/difficulty-classes \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/difficulty-classes/admin

### 简介
支持方法: GET。

- `GET`: List all asset workbench difficulty classes for administration

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "code": "...",
      "name": "...",
      "description": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/difficulty-classes/admin \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/difficulty-classes/{difficulty_code}

### 简介
支持方法: PATCH。

- `PATCH`: The difficulty code is stable and cannot be changed after creation; update the display name, description, enabled state, sort order, or coefficient.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `difficulty_code` | path | string | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `name` | string | 否 | - |
| `description` | string | 否 | - |
| `enabled` | boolean | 否 | - |
| `sort_order` | integer | 否 | - |
| `difficulty_coefficient` | number | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "code": "string",
    "name": "string",
    "description": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Difficulty class not found |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/difficulty-classes/<difficulty_code> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/price-matrix

### 简介
支持方法: GET, POST。

- `GET`: List asset workbench price matrix rules
- `POST`: Create asset workbench price matrix rule

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `worker_type` | query | enum(all/fulltime/parttime) | 否 | - |
| `job_grade` | query | string | 否 | - |
| `difficulty_class` | query | string | 否 | - |
| `enabled` | query | boolean | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "worker_type": "...",
      "job_grade": "...",
      "difficulty_class": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/price-matrix \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `worker_type` | enum(fulltime/parttime) | 是 | - |
| `job_grade` | string | 是 | - |
| `difficulty_class` | string | 是 | Must match an enabled difficulty class code. |
| `unit_price` | number | 是 | - |
| `effective_from` | string | 是 | - |
| `effective_to` | string | 否 | - |
| `remark` | string | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "worker_type": "string",
    "job_grade": "string",
    "difficulty_class": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Overlapping effective range |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/price-matrix \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/price-matrix/{rule_id}

### 简介
支持方法: PATCH。

- `PATCH`: Enable or disable a price matrix rule

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `enabled` | boolean | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "worker_type": "string",
    "job_grade": "string",
    "difficulty_class": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |
| 409 | 见 `error.code` | 见 `deny_code` | Overlapping effective range |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/price-matrix/<rule_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/price-matrix/{rule_id}/supersede

### 简介
支持方法: POST。

- `POST`: Closes the selected rule at the day before the new effective_from and creates a new price rule for the same worker type, grade, and difficulty. Historical rows stay auditable through events, revision numbers, and stored pricing snapshots.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `worker_type` | enum(fulltime/parttime) | 是 | - |
| `job_grade` | string | 是 | - |
| `difficulty_class` | string | 是 | Must match an enabled difficulty class code. |
| `unit_price` | number | 是 | - |
| `effective_from` | string | 是 | - |
| `effective_to` | string | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "worker_type": "string",
    "job_grade": "string",
    "difficulty_class": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |
| 409 | 见 `error.code` | 见 `deny_code` | Overlapping effective range |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/price-matrix/<rule_id>/supersede \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/deduction-rules

### 简介
支持方法: GET, POST。

- `GET`: List asset workbench deduction rules
- `POST`: Create asset workbench deduction rule

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `worker_type` | query | enum(all/fulltime/parttime) | 否 | - |
| `job_grade` | query | string | 否 | - |
| `difficulty_class` | query | string | 否 | - |
| `enabled` | query | boolean | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "worker_type": "...",
      "job_grade": "...",
      "difficulty_class": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/deduction-rules \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `worker_type` | enum(all/fulltime/parttime) | 是 | - |
| `job_grade` | string | 是 | - |
| `difficulty_class` | string | 是 | Use all for wildcard |
| `deduction_amount` | number | 是 | - |
| `effective_from` | string | 是 | - |
| `effective_to` | string | 否 | - |
| `remark` | string | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "worker_type": "string",
    "job_grade": "string",
    "difficulty_class": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Overlapping effective range |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/deduction-rules \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/deduction-rules/{rule_id}

### 简介
支持方法: PATCH。

- `PATCH`: Enable or disable a deduction rule

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `enabled` | boolean | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "worker_type": "string",
    "job_grade": "string",
    "difficulty_class": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/deduction-rules/<rule_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/deduction-rules/{rule_id}/supersede

### 简介
支持方法: POST。

- `POST`: Supersede a deduction rule with a new revision

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `worker_type` | enum(all/fulltime/parttime) | 是 | - |
| `job_grade` | string | 是 | - |
| `difficulty_class` | string | 是 | Use all for wildcard |
| `deduction_amount` | number | 是 | - |
| `effective_from` | string | 是 | - |
| `effective_to` | string | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "worker_type": "string",
    "job_grade": "string",
    "difficulty_class": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |
| 409 | 见 `error.code` | 见 `deny_code` | Overlapping effective range |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/deduction-rules/<rule_id>/supersede \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/welfare-rules

### 简介
支持方法: GET, POST。

- `GET`: List asset workbench welfare rules
- `POST`: Create asset workbench welfare rule

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "rule_name": "...",
      "worker_type": "...",
      "job_grade": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/welfare-rules \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `rule_name` | string | 是 | - |
| `worker_type` | enum(all/fulltime/parttime) | 否 | - |
| `job_grade` | string | 否 | - |
| `rule_type` | string | 否 | - |
| `amount` | number | 是 | - |
| `config_json` | object | 否 | - |
| `effective_from` | string | 是 | - |
| `effective_to` | string | 否 | - |
| `remark` | string | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "rule_name": "string",
    "worker_type": "string",
    "job_grade": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/welfare-rules \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/welfare-rules/{rule_id}

### 简介
支持方法: PATCH。

- `PATCH`: Enable or disable a welfare rule

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `enabled` | boolean | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "rule_name": "string",
    "worker_type": "string",
    "job_grade": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/welfare-rules/<rule_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/welfare-rules/{rule_id}/supersede

### 简介
支持方法: POST。

- `POST`: Supersede a welfare rule with a new row

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `rule_name` | string | 是 | - |
| `worker_type` | enum(all/fulltime/parttime) | 否 | - |
| `job_grade` | string | 否 | - |
| `rule_type` | string | 否 | - |
| `amount` | number | 是 | - |
| `config_json` | object | 否 | - |
| `effective_from` | string | 是 | - |
| `effective_to` | string | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "rule_name": "string",
    "worker_type": "string",
    "job_grade": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/welfare-rules/<rule_id>/supersede \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/promo-coupons

### 简介
支持方法: GET, POST。

- `GET`: List asset workbench promo coupons
- `POST`: Create asset workbench promo coupon

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetTemplateAdmin, AssetSettlement, SuperAdmin。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "coupon_code": "...",
      "coupon_name": "...",
      "mode": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/promo-coupons \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `coupon_code` | string | 是 | - |
| `coupon_name` | string | 是 | - |
| `mode` | enum(fixed_price/markup_amount/markup_rate) | 是 | - |
| `amount` | number | 否 | - |
| `percent` | number | 否 | - |
| `priority` | integer | 否 | - |
| `worker_type` | enum(all/fulltime/parttime) | 否 | - |
| `job_grade` | string | 否 | - |
| `difficulty_class` | string | 否 | Use all for wildcard |
| `eligible_user_ids_json` | array<integer> | 否 | - |
| `eligible_codes_json` | array<string> | 否 | - |
| `effective_from` | string | 是 | - |
| `effective_to` | string | 否 | - |
| `remark` | string | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "coupon_code": "string",
    "coupon_name": "string",
    "mode": "fixed_price"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/promo-coupons \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/promo-coupons/{rule_id}

### 简介
支持方法: PATCH。

- `PATCH`: Enable or disable a promo coupon

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `enabled` | boolean | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "coupon_code": "string",
    "coupon_name": "string",
    "mode": "fixed_price"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/promo-coupons/<rule_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/promo-coupons/{rule_id}/supersede

### 简介
支持方法: POST。

- `POST`: Supersede a promo coupon with a new row

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetTemplateAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `rule_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `coupon_code` | string | 是 | - |
| `coupon_name` | string | 是 | - |
| `mode` | enum(fixed_price/markup_amount/markup_rate) | 是 | - |
| `amount` | number | 否 | - |
| `percent` | number | 否 | - |
| `priority` | integer | 否 | - |
| `worker_type` | enum(all/fulltime/parttime) | 否 | - |
| `job_grade` | string | 否 | - |
| `difficulty_class` | string | 否 | Use all for wildcard |
| `eligible_user_ids_json` | array<integer> | 否 | - |
| `eligible_codes_json` | array<string> | 否 | - |
| `effective_from` | string | 是 | - |
| `effective_to` | string | 否 | - |
| `remark` | string | 否 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "coupon_code": "string",
    "coupon_name": "string",
    "mode": "fixed_price"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Rule not found |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/promo-coupons/<rule_id>/supersede \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/overview-search

### 简介
支持方法: GET。

- `GET`: Unified search across client-visible operational materials, system assets for managers, uploaded files, submissions, and piecework items. Date filters use Beijing business-day input when YYYY-MM-DD is supplied.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | Search by code, order number, filename, template, submitter, or material keyword. |
| `scope` | query | enum(all/operational/files/orders) | 否 | Limits search to operational materials, uploaded files, order/piecework rows, or all sources. |
| `creator` | query | string | 否 | - |
| `date_from` | query | string | 否 | RFC3339 timestamp or YYYY-MM-DD in Beijing time. |
| `date_to` | query | string | 否 | RFC3339 timestamp or YYYY-MM-DD in Beijing time. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "total": 123,
    "page": 123,
    "size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/overview-search \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/drive/directories

### 简介
支持方法: GET。

- `GET`: Lists virtual upload folders derived from submitted files. Non-manager users are scoped to their own uploads.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "directory_id": "...",
      "name": "...",
      "prefix": "...",
      "difficulty_class": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/drive/directories \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/drive/orders

### 简介
支持方法: GET。

- `GET`: Lists virtual order folders within a drive directory. Non-manager users are scoped to their own uploads.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `dir_id` | query | integer | 否 | - |
| `unassigned` | query | boolean | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "order_no": "...",
      "submission_item_id": "...",
      "submission_item_ids": "...",
      "file_count": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/drive/orders \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/drive/files

### 简介
支持方法: GET。

- `GET`: Lists files under a drive directory ordered by upload time. `order_no` is optional legacy/internal trace filtering; normal asset-workbench clients should browse by directory. Non-manager users are scoped to their own uploads.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `dir_id` | query | integer | 否 | - |
| `dir_ids` | query | array<integer> | 否 | Match any selected upload directory. Cannot be used with dir_id. With unassigned=true, also matches files without a directory. |
| `unassigned` | query | boolean | 否 | - |
| `order_no` | query | string | 否 | - |
| `q` | query | string | 否 | Keyword filter across filename, relative path, format, upload directory, uploader, order number, and submission number. |
| `owner` | query | string | 否 | Uploader name/account filter. |
| `owner_user_id` | query | integer | 否 | Exact uploader user ID. Non-manager users may only query their own ID. |
| `worker_type` | query | enum(fulltime/parttime) | 否 | Filter by the uploader's current asset workbench personnel type. Omit for all types. |
| `supplement_date` | query | string | 否 | Exact recorded supplement day, independent of file creation time. Excludes rows without a recorded supplement date. |
| `operation_source` | query | enum(normal_upload/supplement/client_supplement/admin_supplement) | 否 | Filter upload ledger rows by normal upload, all supplements, client supplements, or admin supplements. |
| `created_from` | query | string | 否 | Upload time lower bound. Accepts RFC3339 or YYYY-MM-DD. |
| `created_to` | query | string | 否 | Upload time upper bound. Accepts RFC3339 or YYYY-MM-DD. |
| `sort_by` | query | enum(created_at/owner/creator/directory/category/name/display_name/format/file_type) | 否 | Sort field for upload ledger views. |
| `sort_dir` | query | enum(asc/desc) | 否 | Sort direction. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "submission_id": "...",
      "submission_item_id": "...",
      "submission_no": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid filter |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/drive/files \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/drive/files/export

### 简介
支持方法: GET。

- `GET`: Returns all matching file rows in a single read snapshot for CSV generation, with the same visibility, filters, and sort order as drive files. Pagination parameters do not apply.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `dir_id` | query | integer | 否 | - |
| `dir_ids` | query | array<integer> | 否 | Match any selected upload directory. Cannot be used with dir_id. With unassigned=true, also matches files without a directory. |
| `unassigned` | query | boolean | 否 | - |
| `order_no` | query | string | 否 | - |
| `q` | query | string | 否 | Keyword filter across filename, relative path, format, upload directory, uploader, order number, and submission number. |
| `owner` | query | string | 否 | Uploader name/account filter. |
| `owner_user_id` | query | integer | 否 | Exact uploader user ID. Non-manager users may only query their own ID. |
| `worker_type` | query | enum(fulltime/parttime) | 否 | Filter by the uploader's current asset workbench personnel type. Omit for all types. |
| `supplement_date` | query | string | 否 | Exact recorded supplement day, independent of file creation time. Excludes rows without a recorded supplement date. |
| `operation_source` | query | enum(normal_upload/supplement/client_supplement/admin_supplement) | 否 | Filter upload ledger rows by normal upload, all supplements, client supplements, or admin supplements. |
| `created_from` | query | string | 否 | Upload time lower bound. Accepts RFC3339 or YYYY-MM-DD. |
| `created_to` | query | string | 否 | Upload time upper bound. Accepts RFC3339 or YYYY-MM-DD. |
| `sort_by` | query | enum(created_at/owner/creator/directory/category/name/display_name/format/file_type) | 否 | Sort field for upload ledger views. |
| `sort_dir` | query | enum(asc/desc) | 否 | Sort direction. |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "submission_id": "...",
      "submission_item_id": "...",
      "submission_no": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid filter |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/drive/files/export \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/drive/upload-days

### 简介
支持方法: GET。

- `GET`: Returns distinct Asia/Shanghai upload dates in one calendar month, across all ledger pages. Uses the same visibility and keyword, uploader, directory, personnel type and operation source filters as the upload ledger. The date range selected in the ledger does not constrain this lookup.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `month` | query | string | 是 | - |
| `dir_id` | query | integer | 否 | - |
| `dir_ids` | query | array<integer> | 否 | Match any selected upload directory. Cannot be used with dir_id. With unassigned=true, also matches files without a directory. |
| `unassigned` | query | boolean | 否 | - |
| `q` | query | string | 否 | - |
| `owner` | query | string | 否 | - |
| `owner_user_id` | query | integer | 否 | Exact uploader user ID. Non-manager users may only query their own ID. |
| `worker_type` | query | enum(fulltime/parttime) | 否 | Filter by the uploader's current asset workbench personnel type. Omit for all types. |
| `supplement_date` | query | string | 否 | Exact recorded supplement day, independent of file creation time. Excludes rows without a recorded supplement date. |
| `operation_source` | query | enum(normal_upload/supplement/client_supplement/admin_supplement) | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    "2026-04-25"
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<string> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid month or filter |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/drive/upload-days \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/drive/folder

### 简介
支持方法: GET。

- `GET`: Returns immediate child folders derived from uploaded relative_path values plus direct files under the requested virtual folder. Non-manager users are scoped to their own uploads.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `dir_id` | query | integer | 否 | - |
| `unassigned` | query | boolean | 否 | - |
| `path` | query | string | 否 | Relative virtual folder path inside the selected upload directory. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "path": "string",
    "folders": [
      "..."
    ],
    "files": [
      "..."
    ],
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/drive/folder \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/drive/search

### 简介
支持方法: GET。

- `GET`: Searches uploaded file names, order numbers, and submission numbers. Non-manager users are scoped to their own uploads.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "submission_id": "...",
      "submission_item_id": "...",
      "submission_no": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/drive/search \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/drive/locate

### 简介
支持方法: GET。

- `GET`: Returns one drive file row with locate_page metadata for reveal-in-folder behavior. Non-manager users are scoped to their own uploads.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `file_id` | query | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "submission_id": 123,
    "submission_item_id": 123,
    "submission_no": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | File not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/drive/locate \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/submissions

### 简介
支持方法: GET, POST。

- `GET`: Lists submitted asset workbench batches. Managers can sort by creation time, first file type, or first filename; submitters are scoped to their own submissions.
- `POST`: Creates uploaded work records. Client uploads no longer need a frontend "template/type" selection: when an item omits `difficulty_class`, the backend derives it from the uploaded session's upload-directory difficulty snapshot. New integrations should submit by upload directory and difficulty snapshot, not by legacy template assignment.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetTemplateAdmin, AssetSettlement, HRAdmin, SuperAdmin。
- `POST` 允许角色: AssetSubmitter, AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |
| `submitter_user_id` | query | integer | 否 | - |
| `payee_user_id` | query | integer | 否 | - |
| `business_month` | query | string | 否 | - |
| `status` | query | string | 否 | - |
| `settlement_status` | query | string | 否 | - |
| `order_by` | query | enum(submitted_at/created_at/file_type/file_name) | 否 | - |
| `order_dir` | query | enum(asc/desc) | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "submission_no": "...",
      "submitter_user_id": "...",
      "submitter_name": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/submissions \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `notes` | string | 否 | - |
| `expected_business_month` | string | 否 | Business month displayed to the client when the upload page was rendered. If it differs from server current month, backend returns MONTH_ROLLOVER_REQUIRED unless acknowledged. |
| `month_rollover_ack` | boolean | 否 | Explicit confirmation that a cross-month submission should count to the current server business month. |
| `business_month_override` | string | 否 | Manager-only manual backfill month. Rejected when the target month already has a non-cancelled settlement batch. |
| `items` | array<object> | 是 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "submission": {
      "id": "...",
      "submission_no": "...",
      "submitter_user_id": "...",
      "submitter_name": "..."
    },
    "items": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/submissions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/submissions/{submission_id}/void

### 简介
支持方法: POST。

- `POST`: Voids an entire submission batch before settlement by marking all unsettled items as voided and setting the submission status to `voided`. Source files are retained for audit and download history; this is not a physical delete.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `submission_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `reason` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "submission_no": "string",
    "submitter_user_id": 123,
    "submitter_name": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Submission not found |
| 409 | 见 `error.code` | 见 `deny_code` | Submission contains settled or in-batch items |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/submissions/<submission_id>/void \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/items/{item_id}

### 简介
支持方法: PATCH。

- `PATCH`: Manager or settlement operator can correct order number, difficulty, finalized state, and page count before settlement confirmation. Pricing is recalculated with the item's worker type and job grade snapshot.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `item_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `order_no` | string | 否 | - |
| `difficulty_class` | string | 否 | Must match an enabled difficulty class code. |
| `finalized` | boolean | 否 | - |
| `page_count` | integer | 否 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "submission_id": 123,
    "payee_user_id": 123,
    "entry_kind": "normal"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Submission item not found |
| 409 | 见 `error.code` | 见 `deny_code` | Item is locked by settlement state |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/items/<item_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/items/qc/excel

### 简介
支持方法: POST。

- `POST`: Updates item QC statuses in batch. Excel rows may identify items by `item_id`, or by `order_no` when `business_month` is supplied and the order number is unique in that month.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `multipart/form-data`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `business_month` | string | 否 | - |
| `file` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "updated": [
      "..."
    ],
    "failures": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/items/qc/excel \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@example.xlsx"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/items/reprice-batch/preview

### 简介
支持方法: POST。

- `POST`: Read-only preview for one settlement month and enabled price rule. Uses original submission dates in Asia/Shanghai. Includes only mutable normal works whose ordinary pricing resolver selects the rule. Unpriced works and previously pending-grade works with a resolvable grade are eligible. Already priced works require include_priced. Supports up to 1000 changes per batch.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `rule_id` | integer | 是 | - |
| `business_month` | string | 是 | - |
| `payee_user_id` | integer | 否 | - |
| `payee_user_ids` | array<integer> | 否 | Limit to these accounts. Mutually exclusive with payee_user_id. Omit both to include all applicable personnel. |
| `submitted_from` | string | 否 | - |
| `submitted_to` | string | 否 | - |
| `include_priced` | boolean | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "rule_id": 123,
    "business_month": "string",
    "count": 123,
    "old_gross": 12.3,
    "new_gross": 12.3,
    "items": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid or too broad scope |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/items/reprice-batch/preview \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/items/reprice-batch/confirm

### 简介
支持方法: POST。

- `POST`: Recalculates the preview, locks the settlement month and compares the rule and works before updating their pricing. Applies the batch atomically and records audited before/after amounts. Locked settlement items are excluded.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | any | 视接口 | OpenAPI 声明的整体对象。 |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "updated": 123,
    "old_gross": 12.3,
    "new_gross": 12.3
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid or too broad scope |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Stale preview or a concurrent settlement or rule change |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/items/reprice-batch/confirm \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/error-imports

### 简介
支持方法: GET, POST。

- `GET`: Lists each imported quality-error Excel batch for a settlement month with its own row counts, error count, and currently calculated deduction amount.
- `POST`: Imports quality error deduction records. Deduction amount is not provided by the client; settlement preview and batch generation calculate it from the matched payee profile, difficulty class, error count, and active deduction rules. `order_no` is optional trace data for uploaded file naming and does not drive deduction matching.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- `POST` 允许角色: AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `business_month` | query | string | 是 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "import_no": "...",
      "business_month": "...",
      "uploaded_by": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/error-imports \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `business_month` | string | 是 | - |
| `original_filename` | string | 否 | - |
| `records` | array<object> | 是 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "import_no": "string",
    "business_month": "string",
    "uploaded_by": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Settlement month is locked |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/error-imports \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/error-imports/excel

### 简介
支持方法: POST。

- `POST`: Imports all data sheets atomically. A unique work for the same payee and month determines the payroll row from the original entry kind. The spreadsheet payroll type is optional and cannot override this classification. Missing or ambiguous references block the entire import. A month with an active settlement batch is locked.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `multipart/form-data`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `business_month` | string | 是 | - |
| `file` | string | 是 | - |
| `payroll_overrides` | string | 否 | Legacy parameter. Non-empty overrides are rejected; correct the workbook and preview again. |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "import_no": "string",
    "business_month": "string",
    "uploaded_by": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Settlement month is locked |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/error-imports/excel \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@example.xlsx"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/error-imports/excel/preview

### 简介
支持方法: POST。

- `POST`: Resolves payroll row types from original works and reports blocking rows without creating an import.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `multipart/form-data`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `business_month` | string | 是 | - |
| `file` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "rows": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Settlement month is locked |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/error-imports/excel/preview \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@example.xlsx"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/error-imports/{import_id}

### 简介
支持方法: GET, DELETE。

- `GET`: Get one quality error import batch with row details
- `DELETE`: Removes the import and clears saved actual deductions for each payroll row with a matched error in the deleted import. Active settlement batches lock deletion.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- `DELETE` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `import_id` | path | integer | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {}
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | any | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Import batch not found |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/error-imports/<import_id> \
  -H "Authorization: Bearer $TOKEN"
```

#### DELETE 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `import_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `reason` | string | 是 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "import_no": "string",
    "business_month": "string",
    "uploaded_by": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Import batch not found |
| 409 | 见 `error.code` | 见 `deny_code` | Active settlement batch blocks deletion |

##### curl 示例
```bash
curl -X DELETE https://api.example.com/v1/asset-workbench/error-imports/<import_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/files/{file_id}

### 简介
支持方法: PATCH。

- `PATCH`: Updates the editable display name for one uploaded work file. The original filename and object key remain unchanged.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `file_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `display_name` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "submission_id": 123,
    "submission_item_id": 123,
    "upload_directory_id": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | File not found |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/files/<file_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/files/{file_id}/preview

### 简介
支持方法: GET。

- `GET`: Returns preview metadata for one uploaded work file. Submitters can access only their own files; managers and settlement roles can access visible workbench files. Opening a legacy PSB without a preview can queue generation of a bounded preview. Use the download endpoint for the original PSB.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `file_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "file_id": 123,
    "status": "pending",
    "preparing": true,
    "preview_url": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | File not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/files/<file_id>/preview \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/files/{file_id}/download

### 简介
支持方法: GET。

- `GET`: Get uploaded work file download info

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `file_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "file_id": 123,
    "filename": "string",
    "mime_type": "string",
    "file_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | File not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/files/<file_id>/download \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/files/{file_id}/archive

### 简介
支持方法: GET。

- `GET`: Lists folders and files inside an uploaded archive without extracting it into the workbench drive. Supports ZIP, RAR, TAR and 7z virtual browsing.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `file_id` | path | integer | 是 | - |
| `path` | query | string | 否 | Virtual folder path inside the archive. |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "file_id": 123,
    "path": "string",
    "format": "string",
    "folders": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request or unsupported archive format |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | File not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/files/<file_id>/archive \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/files/{file_id}/archive/entry

### 简介
支持方法: GET。

- `GET`: Streams a single file entry from a ZIP, RAR, TAR or 7z archive for inline preview or download. This endpoint returns file bytes rather than the standard JSON envelope.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `file_id` | path | integer | 是 | - |
| `path` | query | string | 是 | - |
| `disposition` | query | enum(inline/attachment) | 否 | - |
| `rendition` | query | enum(thumbnail/large-jpeg-thumbnail/embedded-preview/display-jpeg) | 否 | With inline disposition, thumbnail requests a reduced JPEG or PNG for directory tiles. Returns original bytes for other formats or when resizing is unsuitable. large-jpeg-thumbnail requests only a reduced JPEG for entries over 2 MiB and up to 48 MiB. display-jpeg returns the original for ordinary JPEGs and a reduced HD rendition up to 2560 pixels on its longest edge for oversized JPEGs. embedded-preview requests an embedded JPEG from the first 2 MiB of a TIFF. If the requested representation is unavailable, returns 204. Downloads always return the original. |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/octet-stream`

```json
"string"
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `body` | string | 视接口 | OpenAPI 声明的整体对象。 |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | File or entry not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/files/<file_id>/archive/entry \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/files/batch-move

### 简介
支持方法: POST。

- `POST`: Moves all active files of each selected submission item together. Submitters can move their own normal uploads awaiting quality review, including priced works. Supplement and settlement-locked items are rejected. The operation replaces the original difficulty and pricing with the target directory's difficulty and recalculated amount on the same item, preserves item and page counts, refreshes submission totals, and records audit events.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `file_ids` | array<integer> | 是 | - |
| `upload_directory_id` | integer | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "files": [
      "..."
    ],
    "deleted": [
      "..."
    ],
    "failures": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Upload directory not found |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/files/batch-move \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/files/batch-delete

### 简介
支持方法: POST。

- `POST`: Soft-deletes complete unsettled priced works. All active files belonging to the same submission item must be selected together; partial folder-work deletion and settlement-locked items are rejected. The related item is voided once and submission totals are refreshed. Submitters may delete only their own files; managers may delete any unlocked work.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `file_ids` | array<integer> | 是 | - |
| `reason` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "files": [
      "..."
    ],
    "deleted": [
      "..."
    ],
    "failures": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/files/batch-delete \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/system-search

### 简介
支持方法: GET。

- `GET`: Manager-only read-only material source search. Defaults to system + external assets, supports page/page_size pagination, and accepts legacy `limit` as page_size.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | - |
| `source` | query | enum(all/system/external) | 否 | Source bucket for publishable material search. Defaults to `all`. |
| `format_category` | query | enum(all/image/design/pdf/video/archive) | 否 | Optional coarse file format category for narrowing batchable material search results. |
| `business_lane` | query | enum(all/customization/normal) | 否 | Optional system-resource business category. `customization` means 定制; `normal` means 常规. External resources are excluded when this filter is set. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |
| `limit` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "total": 123,
    "page": 123,
    "size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/system-search \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/materials/groups

### 简介
支持方法: GET。

- `GET`: Groups materials by SKU namespace or external directory fallback. Group keys are namespaced, for example `sku:ABC123`, `ext-sku:ABC123`, `ext-dir:/p3/path`, or `system-asset:123`.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | - |
| `source` | query | enum(all/system/external) | 否 | - |
| `format_category` | query | enum(all/image/design/pdf/video/archive) | 否 | Optional coarse file format category applied before grouping. |
| `business_lane` | query | enum(all/customization/normal) | 否 | Optional system-resource business category. `customization` means 定制; `normal` means 常规. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "total": 123,
    "page": 123,
    "size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/materials/groups \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/materials/group-files

### 简介
支持方法: GET。

- `GET`: List files inside one material group

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `group_key` | query | string | 是 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "group_key": "string",
    "items": [
      "..."
    ],
    "total": 123,
    "page": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/materials/group-files \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/materials/browse

### 简介
支持方法: GET。

- `GET`: Manager-only virtual material browser. Root returns system and external top-level folders; a folder path returns direct child folders and direct files without changing preview/download semantics.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `path` | query | string | 否 | Virtual folder path. Empty string means root; examples include `/系统资源`, `/quark`, and `/p3/仓库素材区`. |
| `source` | query | enum(all/system/external) | 否 | Source bucket to browse. Defaults to `all`. |
| `format_category` | query | enum(all/image/design/pdf/video/archive) | 否 | Optional coarse file format category for direct files returned from the current folder. |
| `business_lane` | query | enum(all/customization/normal) | 否 | Optional system-resource business category. `customization` means 定制; `normal` means 常规. External folders are hidden when this filter is set. |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |
| `limit` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "path": "string",
    "folders": [
      "..."
    ],
    "files": [
      "..."
    ],
    "total": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/materials/browse \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/settlement/quality-actual-deductions

### 简介
支持方法: GET, PUT。

- `GET`: List manual quality deductions for a payroll month
- `PUT`: Actual net uses the manual deduction only, with zero when no amount was entered. Saving any amount, including zero, requires matching imported quality records for the selected person, month and payroll row type. Only the latest amount for that person, month and row type applies. Net due uses the rule-based deduction. Batch generation freezes both calculations. Generated or confirmed batches lock edits for the month.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- `PUT` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `business_month` | query | string | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "business_month": "string",
    "locked": true,
    "eligible_payroll_rows": [
      "..."
    ],
    "deductions": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid or future payroll month |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/settlement/quality-actual-deductions \
  -H "Authorization: Bearer $TOKEN"
```

#### PUT 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `business_month` | string | 是 | - |
| `payee_user_id` | integer | 是 | - |
| `payroll_row_type` | enum(normal_piecework/supplement_piecework) | 否 | - |
| `quality_actual_deduction_amount` | number | 是 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "payee_user_id": 123,
    "business_month": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid amount |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Personnel profile not found |
| 409 | 见 `error.code` | 见 `deny_code` | Payroll month is locked |

##### curl 示例
```bash
curl -X PUT https://api.example.com/v1/asset-workbench/settlement/quality-actual-deductions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/settlement/preview

### 简介
支持方法: GET。

- `GET`: Preview settlement and actual net pay

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `business_month` | query | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "business_month": "string",
    "rows": [
      "..."
    ],
    "totals": {
      "payee_user_id": "...",
      "payee_name": "...",
      "worker_type": "...",
      "item_count": "..."
    },
    "payroll_rows": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/settlement/preview \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/settlement/batches

### 简介
支持方法: POST。

- `POST`: Incomplete payout information does not prevent generation. Confirmation rechecks current profiles.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `business_month` | string | 是 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "batch_no": "string",
    "business_month": "string",
    "status": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 是 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid month or no settleable work |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Settlement state conflict |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/settlement/batches \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/settlement/batches/{batch_id}/confirm

### 简介
支持方法: POST。

- `POST`: A failed profile check prevents confirmation and returns all affected payees once, ordered by user ID.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `batch_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "status": "ok"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid batch ID or no payable items |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Batch not found |
| 409 | 见 `error.code` | 见 `deny_code` | Batch state conflict or incomplete payout profiles |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/settlement/batches/<batch_id>/confirm \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/settlement/batches/{batch_id}

### 简介
支持方法: GET。

- `GET`: Get settlement batch details and frozen payroll lines

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `batch_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "batch": {},
    "items": [
      "..."
    ],
    "payroll_rows": [
      "..."
    ],
    "actual_net_amount": 12.3
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid batch ID |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Batch not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/settlement/batches/<batch_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/settlement/batches/{batch_id}/reverse-confirmation

### 简介
支持方法: POST。

- `POST`: Super-admin-only compensating transition for an incorrectly confirmed batch. The caller must attest that payroll has not been paid, provide the exact batch number and a reason, and the batch must have no settlement adjustments. The batch becomes `cancelled`; linked submission items return to `unsettled`, linked supplements return to `approved`, and their batch links are cleared. Original settlement items, payout snapshots, confirmation metadata, totals, and audit evidence are retained permanently.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `batch_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `reason` | string | 是 | Human-reviewed reason stored in the immutable audit event and batch cancellation metadata. |
| `expected_batch_no` | string | 是 | Exact batch number shown in the confirmation dialog, submitted by the client for comparison with the locked batch. |
| `confirm_unpaid` | enum(True) | 是 | Required operator attestation that payroll for this batch has not been paid. Paid batches must use adjustments instead. |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "batch_id": 123,
    "status": "cancelled"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Super administrator role required |
| 404 | 见 `error.code` | 见 `deny_code` | Settlement batch not found |
| 409 | 见 `error.code` | 见 `deny_code` | Batch is not confirmed |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/settlement/batches/<batch_id>/reverse-confirmation \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/my/supplement-months

### 简介
支持方法: GET。

- `GET`: Returns only the authenticated uploader's enabled, unlocked current or historical months, independently of income visibility.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "payee_user_id": 123,
    "months": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/my/supplement-months \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/settlement/supplement-permissions

### 简介
支持方法: GET, PUT。

- `GET`: Lists per-person, per-payroll-month supplement switches, including historical months. Permissions can be closed at any time; a generated or confirmed batch locks supplement entry for the whole month even if a permission remains enabled.
- `PUT`: Opens supplement entry for a current or historical payroll month with no generated or confirmed settlement batch, or closes an existing permission. Cancelled batches do not lock the month. Future months are rejected. Opening and submission serialize with batch generation; the target supplement date does not control the payroll month.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- `PUT` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `payee_user_id` | query | integer | 否 | - |
| `business_month` | query | string | 否 | - |
| `enabled` | query | boolean | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "submission_item_id": "...",
      "payee_user_id": "...",
      "business_month": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/settlement/supplement-permissions \
  -H "Authorization: Bearer $TOKEN"
```

#### PUT 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `payee_user_id` | integer | 是 | - |
| `business_month` | string | 是 | - |
| `enabled` | boolean | 是 | - |
| `reason` | string | 否 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "submission_item_id": 123,
    "payee_user_id": 123,
    "business_month": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid or future month |
| 409 | 见 `error.code` | 见 `deny_code` | Month locked by a generated or confirmed batch |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X PUT https://api.example.com/v1/asset-workbench/settlement/supplement-permissions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/settlement/supplement-eligible-months

### 简介
支持方法: GET。

- `GET`: Returns descending Asia/Shanghai payroll months from the current month through the earliest recorded workbench business month (at least the previous month), excluding every month with a generated or confirmed batch. Cancelled batches do not lock the month. Saving permissions and submitting supplements revalidate the month; this list is not authorization to submit.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `payee_user_id` | query | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "months": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid payee_user_id |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/settlement/supplement-eligible-months \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/performance-dashboard

### 简介
支持方法: GET。

- `GET`: Active workbench membership and either asset.manage or asset_workbench.settlement.manage are required. Daily rows follow Shanghai submission dates and supplement target dates, falling back to supplement creation dates. Monthly rows cover entire settlement months touched by the range. Daily and monthly series each include one preceding period for comparisons. Range totals include one row per worker with work on the selected dates (inclusive), using the daily calendar without comparison dates. Empty periods have no rows. Only settlement administrators receive range and monthly gross piecework amounts, including approved supplements before deductions, welfare and adjustments.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `date_from` | query | string | 是 | - |
| `date_to` | query | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "date_from": "2026-04-25",
    "date_to": "2026-04-25",
    "can_view_pay": true,
    "a_coefficient": 12.3,
    "difficulty_classes": [
      "..."
    ],
    "daily": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid or future date range |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/performance-dashboard \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/settlement/report

### 简介
支持方法: GET。

- `GET`: Whole-month piecework report, including open and active-batch work. Counts and coefficient subtotals are per payroll row. Monthly coefficient and contribution rate repeat for the same person across row types. Group benchmarks are arithmetic means of personal monthly error rates among workers of that type with positive page and error counts. Workers with no errors do not contribute to the benchmark. A worker type with no eligible workers has no benchmark.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `business_month` | query | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "business_month": "string",
    "difficulty_coefficients": {},
    "worker_type_average_error_rates": {
      "fulltime": "...",
      "parttime": "..."
    },
    "difficulty_classes": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/settlement/report \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/settlement/supplements

### 简介
支持方法: GET, POST。

- `GET`: Lists settlement supplement rows. Settlement roles can page, sort, and exact-filter by payee, month, difficulty class, file/work name, status, and supplement date.
- `POST`: Creates one supplement in an unlocked current or historical payroll month. Future months and months with generated or confirmed batches are rejected. Settlement roles may create a manual row. Asset submitters may create only their own row, must supply uploaded `upload_session_ids`, and must still have an enabled permission for the selected month when the transaction locks the permission row. Submission serializes with batch generation and rechecks the month inside the transaction. Uploaded supplements reuse normal upload directories, pricing, file query, and preview, but their linked submission item has `entry_kind=supplement` and is excluded from normal piecework settlement. The target supplement date does not change its payroll month.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSettlement, SuperAdmin。
- `POST` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `business_month` | query | string | 否 | - |
| `payee_user_id` | query | integer | 否 | - |
| `difficulty_class` | query | string | 否 | Exact recorded difficulty class code, such as A, B, or C. Omit to include all classes. |
| `order_no` | query | string | 否 | - |
| `status` | query | enum(draft/approved/in_batch/settled/voided) | 否 | - |
| `supplement_date` | query | string | 否 | Exact supplement date filter. |
| `supplement_date_from` | query | string | 否 | Inclusive supplement date lower bound. |
| `supplement_date_to` | query | string | 否 | Inclusive supplement date upper bound. |
| `sort_by` | query | enum(id/business_month/payee_user_id/order_no/supplement_date/status/gross_amount/created_at/updated_at) | 否 | - |
| `sort_dir` | query | enum(asc/desc) | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "payee_user_id": "...",
      "business_month": "...",
      "linked_batch_id": "..."
    }
  ],
  "pagination": {
    "total": 123,
    "page": 123,
    "page_size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |
| `pagination` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/settlement/supplements \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `payee_user_id` | integer | 是 | - |
| `business_month` | string | 是 | - |
| `order_no` | string | 是 | File/work display name used for duplicate hints. |
| `supplement_date` | string | 否 | Historical target date for display and duplicate checks; it may be outside business_month. |
| `difficulty_class` | string | 是 | - |
| `finalized` | boolean | 否 | - |
| `page_count` | integer | 是 | - |
| `gross_amount` | number | 是 | - |
| `status` | enum(draft/approved) | 否 | - |
| `upload_session_ids` | array<string> | 否 | Uploaded asset-workbench sessions. Required for a non-settlement actor; all sessions must belong to the actor and use one upload-directory difficulty. |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "payee_user_id": 123,
    "business_month": "string",
    "linked_batch_id": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 409 | 见 `error.code` | 见 `deny_code` | Month locked by a generated or confirmed batch |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/settlement/supplements \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/profiles/{user_id}/settlement-visibility

### 简介
支持方法: PATCH。

- `PATCH`: Personnel/settlement administrators can independently hide or show the owner's income page. Defaults to visible. Does not modify pricing, earned amounts, upload permissions or administrator settlement access. Changes are audited. Self-profile updates cannot change this setting.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: HRAdmin, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `user_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `visible` | boolean | 是 | - |
| `reason` | string | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "user_id": 123,
    "settlement_visible": true
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid personnel id or missing boolean |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Not a personnel or settlement administrator |
| 404 | 见 `error.code` | 见 `deny_code` | Personnel profile not found |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/profiles/<user_id>/settlement-visibility \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/settlement/my

### 简介
支持方法: GET。

- `GET`: Owner-scoped consistent income snapshot of all months. Combines unsettled priced works and approved unbatched supplements with generated and confirmed ledger snapshots exactly once. Excludes voided works, draft/voided supplements and cancelled batches from income. Unpriced works are counted separately. A month is confirmed only when no pending works or batches remain. Confirmation is not proof of bank payment. Denied when the owner's settlement_visible flag is false. supplement_permissions lists enabled, unlocked current and historical month permissions; supplement_permission is the current-month subset for older clients. supplements includes all non-voided owner rows across months without a first-page limit. Permissions are rechecked at submission.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetTemplateAdmin, AssetSettlement, HRAdmin, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "current_month": "string",
    "estimated_net_amount": 12.3,
    "generated_at": "2026-04-25T10:30:41Z",
    "refresh_after_seconds": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Inactive membership or unsupported role |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/settlement/my \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/settlement/supplements/excel

### 简介
支持方法: POST。

- `POST`: Batch-creates approved supplement rows in an unlocked current or historical payroll month. Optional `supplement_date` cells do not change the payroll month. Each row rechecks the month lock, payee/month permission and duplicate hints, and serializes with settlement batch generation.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `multipart/form-data`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `business_month` | string | 是 | - |
| `file` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "created": [
      "..."
    ],
    "failures": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/settlement/supplements/excel \
  -H "Authorization: Bearer $TOKEN" \
  -F "file=@example.xlsx"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/settlement/supplements/batch-delete

### 简介
支持方法: POST。

- `POST`: Atomically marks every requested supplement as `voided`, soft-deletes all linked upload files, voids the linked supplement submission items, and removes their amounts from unsettled totals. Submitters and managers may delete only their own supplement rows; settlement roles may delete any payee's rows. If any row is missing, unauthorized, already in a batch, settled, or voided, no requested row is changed.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `supplement_ids` | array<integer> | 是 | - |
| `reason` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "deleted_ids": [
      "..."
    ],
    "supplements": [
      "..."
    ]
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request or missing reason |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden because a requested row belongs to another payee |
| 404 | 见 `error.code` | 见 `deny_code` | One or more supplements were not found |
| 409 | 见 `error.code` | 见 `deny_code` | One or more supplements are already in batch |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/settlement/supplements/batch-delete \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## DELETE /v1/asset-workbench/settlement/supplements/{supplement_id}

### 简介
支持方法: DELETE。

- `DELETE`: Atomically marks the supplement as `voided`, soft-deletes linked upload files, voids the linked supplement submission item, and removes its amount from unsettled totals. Submitters and managers may delete only their own rows; settlement roles may delete any payee's row. In-batch, settled, and already-voided rows are protected.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `DELETE` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `supplement_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `reason` | string | 是 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "payee_user_id": 123,
    "business_month": "string",
    "linked_batch_id": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden because the supplement belongs to another payee |
| 404 | 见 `error.code` | 见 `deny_code` | Supplement not found |
| 409 | 见 `error.code` | 见 `deny_code` | Supplement is already in batch or settled |

### curl 示例
```bash
curl -X DELETE https://api.example.com/v1/asset-workbench/settlement/supplements/<supplement_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/upload-sessions

### 简介
支持方法: POST。

- `POST`: Creates a direct-upload session. Files no larger than the configured OSS part size use a single PUT; larger files use multipart upload. PSB design source files use the same upload path. A directory restricted by extension must include `psb` to allow PSB by extension. When upload directories are configured, `upload_directory_id` is required and the session stores the directory name, prefix, and difficulty snapshot. `file_hash` is optional metadata and is not required before upload starts.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `original_filename` | string | 是 | - |
| `file_size` | integer | 是 | - |
| `mime_type` | string | 是 | - |
| `file_hash` | string | 否 | - |
| `upload_directory_id` | integer | 否 | - |
| `upload_batch_id` | string | 否 | - |
| `relative_path` | string | 否 | Browser folder-upload path such as folder/sub/file.jpg. Backend normalizes and rejects unsafe segments. |
| `is_folder_upload` | boolean | 否 | - |
| `expected_business_month` | string | 否 | - |

### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "session": {
      "id": "...",
      "session_id": "...",
      "status": "...",
      "object_key": "..."
    },
    "plan": {}
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/upload-sessions \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/upload-sessions/{session_id}/complete

### 简介
支持方法: POST。

- `POST`: Completes multipart uploads with ordered ETags. For a single-part session, the body may be empty and the backend verifies that the signed PUT created the expected OSS object.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `session_id` | path | string | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `parts` | array<object> | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "session_id": "string",
    "status": "string",
    "object_key": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Upload session not found |
| 409 | 见 `error.code` | 见 `deny_code` | Upload session cannot be completed from current state |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/upload-sessions/<session_id>/complete \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/upload-sessions/{session_id}/cancel

### 简介
支持方法: POST。

- `POST`: Cancels an owned upload session and aborts or removes its pending OSS upload object when applicable. Asset settlement users may cancel sessions they created while associating a file with an administrator-entered supplement.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `session_id` | path | string | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "session_id": "string",
    "status": "string",
    "object_key": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Upload session not found |
| 409 | 见 `error.code` | 见 `deny_code` | Upload session cannot be cancelled from current state |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/upload-sessions/<session_id>/cancel \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/upload-directories

### 简介
支持方法: GET, POST。

- `GET`: Client-visible upload destinations. When this list is non-empty, upload session creation requires `upload_directory_id`; each directory also carries the pricing/difficulty class used by client uploads.
- `POST`: Create asset workbench upload directory

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, AssetSettlement, SuperAdmin。
- `POST` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "name": "...",
      "oss_prefix": "...",
      "description": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/upload-directories \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `name` | string | 是 | - |
| `oss_prefix` | string | 是 | Relative OSS prefix under asset-workbench/uploads. |
| `description` | string | 否 | - |
| `difficulty_class` | string | 是 | Must match an enabled difficulty class code. |
| `allowed_file_types` | array<string> | 否 | Empty or omitted means all formats are allowed. Values may be file extensions without dots, MIME types, or wildcard MIME groups such as image/*. |
| `enabled` | boolean | 否 | - |
| `sort_order` | integer | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "name": "string",
    "oss_prefix": "string",
    "description": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/upload-directories \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/upload-directories/admin

### 简介
支持方法: GET。

- `GET`: List all asset workbench upload directories for administration

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "name": "...",
      "oss_prefix": "...",
      "description": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/upload-directories/admin \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/upload-directories/{directory_id}

### 简介
支持方法: PATCH。

- `PATCH`: Update asset workbench upload directory

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `directory_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `name` | string | 否 | - |
| `oss_prefix` | string | 否 | - |
| `description` | string | 否 | - |
| `difficulty_class` | string | 否 | Must match an enabled difficulty class code. |
| `allowed_file_types` | array<string> | 否 | Empty or omitted means all formats are allowed. Values may be file extensions without dots, MIME types, or wildcard MIME groups such as image/*. |
| `enabled` | boolean | 否 | - |
| `sort_order` | integer | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "name": "string",
    "oss_prefix": "string",
    "description": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Upload directory not found |

### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/upload-directories/<directory_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/client-materials

### 简介
支持方法: GET, POST。

- `GET`: Returns enabled materials for clients. AssetManager/SuperAdmin may pass `admin=1` to include disabled materials.
- `POST`: Publishes an external asset or pins a task resource group's current finalized revision. Resource-group publications remain fixed until an explicit update.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, SuperAdmin。
- `POST` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### GET 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `admin` | query | boolean | 否 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": [
    {
      "id": "...",
      "asset_id": "...",
      "source_type": "...",
      "source_ref": "..."
    }
  ]
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | array<object> | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/client-materials \
  -H "Authorization: Bearer $TOKEN"
```

#### POST 细节

##### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `asset_id` | integer | 否 | - |
| `source_type` | enum(external_asset/task_resource_group) | 否 | - |
| `source_ref` | string | 否 | - |
| `resource_id` | string | 否 | - |
| `resource_group_id` | integer | 否 | - |
| `finalized_revision_id` | integer | 否 | Must equal the resource group's current finalized revision when publishing. |
| `cover_revision_item_id` | integer | 否 | - |
| `title` | string | 否 | - |
| `description` | string | 否 | - |
| `enabled` | boolean | 否 | - |
| `sort_order` | integer | 否 | - |

##### 响应体 schema
成功响应: `201 application/json`

```json
{
  "data": {
    "id": 123,
    "asset_id": 123,
    "source_type": "external_asset",
    "source_ref": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

##### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/client-materials \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/client-materials/batch-update

### 简介
支持方法: POST。

- `POST`: Batch publishes selected system/external assets to client materials, or enables, disables, or removes existing client material publications. This synchronous endpoint is capped for selected-item operations; large folder-recursive operations should be promoted to an async task.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `action` | enum(publish/enable/disable/remove) | 是 | - |
| `items` | array<object> | 否 | - |
| `folders` | array<object> | 否 | Folder scopes resolved by backend. `include_children=true` recursively includes visible child folders up to the synchronous limit. |
| `query` | string | 否 | Optional current search keyword scope. |
| `source` | enum(all/system/external) | 否 | - |
| `format_category` | enum(all/image/design/pdf/video/archive) | 否 | - |
| `business_lane` | enum(all/customization/normal) | 否 | - |
| `selection_scope` | enum(selected/current_page/current_folder/current_folder_recursive/current_filter) | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "requested": 123,
    "created": 123,
    "updated": 123,
    "enabled": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/client-materials/batch-update \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/client-materials/search

### 简介
支持方法: GET。

- `GET`: Paginated search over materials published to clients. Non-manager users only receive enabled materials.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `q` | query | string | 否 | - |
| `sku` | query | string | 否 | - |
| `creator` | query | string | 否 | - |
| `admin` | query | boolean | 否 | - |
| `page` | query | integer | 否 | - |
| `page_size` | query | integer | 否 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "total": 123,
    "page": 123,
    "size": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/client-materials/search \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## PATCH /v1/asset-workbench/client-materials/{material_id}

### 简介
支持方法: PATCH, DELETE。

- `PATCH`: Update client material publication
- `DELETE`: Delete client material publication

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `PATCH` 允许角色: AssetManager, SuperAdmin。
- `DELETE` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

#### PATCH 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `material_id` | path | integer | 是 | - |

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `asset_id` | integer | 否 | - |
| `source_type` | enum(external_asset/task_resource_group) | 否 | - |
| `source_ref` | string | 否 | - |
| `resource_id` | string | 否 | - |
| `resource_group_id` | integer | 否 | - |
| `finalized_revision_id` | integer | 否 | Must equal the resource group's current finalized revision when republishing. |
| `cover_revision_item_id` | integer | 否 | - |
| `title` | string | 否 | - |
| `description` | string | 否 | - |
| `enabled` | boolean | 否 | - |
| `sort_order` | integer | 否 | - |

##### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "id": 123,
    "asset_id": 123,
    "source_type": "external_asset",
    "source_ref": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Client material not found |

##### curl 示例
```bash
curl -X PATCH https://api.example.com/v1/asset-workbench/client-materials/<material_id> \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

#### DELETE 细节

##### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `material_id` | path | integer | 是 | - |

请求体: 无请求体。

##### 响应体 schema
成功响应: `200`

无 JSON 响应体或响应体由文件流承载。

##### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Client material not found |

##### curl 示例
```bash
curl -X DELETE https://api.example.com/v1/asset-workbench/client-materials/<material_id> \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/client-materials/{material_id}/download

### 简介
支持方法: GET。

- `GET`: Returns a direct download manifest only when the material is published and enabled for clients. External netdisk files without a public source URL are queued for OSS preparation and temporarily return an empty `download_url` with `access_hint=external_netdisk_prepare_required`; clients should poll this endpoint until the signed OSS URL is ready.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `material_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "download_mode": "string",
    "download_url": "string",
    "access_hint": "string",
    "preview_available": true
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Client material not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/client-materials/<material_id>/download \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/client-materials/{material_id}/preview

### 简介
支持方法: GET。

- `GET`: Returns preview metadata for a published client material without opening system asset search to submitters and without recording a download event. External materials return OSS/public preview URLs when ready, or `pending` while backend preview generation is queued.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetSubmitter, AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `material_id` | path | integer | 是 | - |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "asset_id": 123,
    "source_type": "external_asset",
    "source_ref": "string",
    "status": "ready"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |
| 404 | 见 `error.code` | 见 `deny_code` | Client material not found |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/client-materials/<material_id>/preview \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## POST /v1/asset-workbench/client-materials/batch-download

### 简介
支持方法: POST。

- `POST`: Builds a direct-download manifest for published client material IDs. The backend does not open system search to clients.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `POST` 允许角色: AssetSubmitter, AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

无 path/query/header 参数。

Content-Type: `application/json`

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `material_ids` | array<integer> | 是 | - |
| `naming_mode` | enum(business/original) | 否 | - |

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "items": [
      "..."
    ],
    "failures": [
      "..."
    ],
    "success_count": 123,
    "failure_count": 123
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 400 | 见 `error.code` | 见 `deny_code` | Invalid request |
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X POST https://api.example.com/v1/asset-workbench/client-materials/batch-download \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"example":"value"}'
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

## GET /v1/asset-workbench/system-assets/{asset_id}/preview

### 简介
支持方法: GET。

- `GET`: Returns preview metadata for a read-only system asset in the asset workbench. The endpoint reuses the main asset-center preview semantics, including OSS image transforms and backend-derived preview/design-thumb assets for source formats such as PSD/AI/PDF/TIFF when available.

### 鉴权与 RBAC
- 需要 Bearer token(`Authorization: Bearer <token>`)，除非本节标为公开。
- `GET` 允许角色: AssetManager, SuperAdmin。
- 字段级授权: 以后端返回的 `error.code` / `deny_code` 为准。

### 请求体 schema
参数:

| 参数 | 位置 | 类型 | 必填 | 说明 |
|---|---|---|---|---|
| `asset_id` | path | integer | 是 | - |
| `rendition` | query | enum(preview/thumbnail) | 否 | Use `thumbnail` for a low-bandwidth gallery rendition; defaults to the full preview rendition. |

请求体: 无请求体。

### 响应体 schema
成功响应: `200 application/json`

```json
{
  "data": {
    "asset_id": 123,
    "status": "ready",
    "preparing": true,
    "preview_url": "string"
  }
}
```

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `data` | object | 否 | - |

### 错误码
| HTTP | code | deny_code | 说明 |
|---|---|---|---|
| 401 | 见 `error.code` | 见 `deny_code` | Unauthenticated |
| 403 | 见 `error.code` | 见 `deny_code` | Forbidden |

### curl 示例
```bash
curl -X GET https://api.example.com/v1/asset-workbench/system-assets/<asset_id>/preview \
  -H "Authorization: Bearer $TOKEN"
```

### 前端最佳实践
- `GET /v1/tasks/{id}/detail` 是 V1.1-A1 优化后的首屏聚合接口，生产 warm P99 约 32.933ms。
- 任务主流程读接口已统一为 task-facing 登录角色全量可见；接单、编辑、审核、上传、归档等动作仍以后端返回的权限/状态判定为准。
- 创建任务时前端应优先提交 `i_id`；`category_code` 是后端兼容字段，不作为新前端必填项。
- `sync_erp_on_create=true` 时，后端会在创建后用产品名称、SKU 与 i_id 触发前置 ERP upsert。
- 模块动作按后端工作流状态机判定，前端不要本地推断可执行性作为最终权限。
- 只使用本文列出的当前 V8 路径；已退役路径不再提供兼容入口。
- 失败时必须展示 `error.code` 或 `deny_code`，不要只显示 HTTP 状态码。

