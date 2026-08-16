# API 接口说明

## 通用约定

- 基础路径：`/api`
- 请求与响应均为 JSON 格式，`Content-Type: application/json`
- 错误响应格式：`{"error": "错误信息"}`
- 成功响应返回对应资源或资源列表

## 1. 登记染缸

- **端点**：`POST /api/dyebaths`
- **请求体**：
```json
{
  "id": "D001",
  "name": "一号染缸"
}
```
- **成功响应**：`201 Created`，返回染缸对象。
- **错误**：`400 Bad Request`（ID 或名称为空）。

## 2. 登记色批

- **端点**：`POST /api/batches`
- **请求体**：
```json
{
  "id": "B001",
  "dyebath_id": "D001"
}
```
- **成功响应**：`201 Created`，返回批次对象（状态为 `MEASURING`，轮次为 1）。
- **错误**：
  - `400 Bad Request`：ID 或染缸 ID 为空，或染缸不存在。

## 3. 添加测量

- **端点**：`POST /api/batches/{batchID}/measurements`
- **请求体**：
```json
{
  "id": "M1",
  "standard_value": 100.0,
  "measured_value": 104.5,
  "tolerance": 5.0
}
```
- `id` 可为空，服务端自动生成。
- **成功响应**：`200 OK`，返回更新后的批次。
- **错误**：
  - `400 Bad Request`：批次不存在、非测量中状态、请求体格式错误等。

## 4. 完成测量

- **端点**：`POST /api/batches/{batchID}/complete-measuring`
- **请求体**：无。
- **成功响应**：`200 OK`，状态变为 `READY_FOR_REVIEW`。
- **错误**：
  - `400 Bad Request`：批次不存在、当前状态不是测量中。

## 5. 提交复核

- **端点**：`POST /api/batches/{batchID}/submit-review`
- **请求体**：无。
- **成功响应**：`200 OK`，状态变为 `PENDING_REVIEW`。
- **错误**：
  - `400 Bad Request`：批次不存在、状态不是 `READY_FOR_REVIEW`。

## 6. 批准放行

- **端点**：`POST /api/batches/{batchID}/approve`
- **请求体**：无。
- **成功响应**：`200 OK`，状态变为 `APPROVED`。
- **错误**：
  - `400 Bad Request`：批次不存在、状态不是 `PENDING_REVIEW`。
  - `422 Unprocessable Entity`：当前轮次存在超差测量，禁止批准。

## 7. 退回返工

- **端点**：`POST /api/batches/{batchID}/rework`
- **请求体**：无。
- **成功响应**：`200 OK`，状态变为 `MEASURING`，轮次加 1。
- **错误**：
  - `400 Bad Request`：批次不存在、状态不是 `PENDING_REVIEW`。

## 8. 查询待复核批次

- **端点**：`GET /api/batches/pending-review`
- **成功响应**：`200 OK`，返回批次列表（状态为 `PENDING_REVIEW`）。

## 9. 获取批次详情

- **端点**：`GET /api/batches/{batchID}`
- **成功响应**：`200 OK`，返回批次对象（包含所有历史测量）。
- **错误**：`404 Not Found`（批次不存在）。

## 状态流转

```
MEASURING ──完成测量──> READY_FOR_REVIEW ──提交复核──> PENDING_REVIEW
    ^                                                      |
    └──────────────────退回返工────────────────────────────┘
                                                        |
                                                    批准放行
                                                        v
                                                     APPROVED
```

- 退回返工后当前轮次结束，新轮次从 `MEASURING` 开始。
- 旧轮次测量保留在 `Measurements` 中，但带有旧轮次号，不参与新轮次判定。
- 同一时刻只能有一个活动轮次（`PENDING_REVIEW` 状态不会与其他状态共存）。

## 容差判定规则

对每个测量：若 `|实测值 - 标准值| > 容差`，则该测量超差。任一当前轮次测量超差，则批次不能批准放行。
