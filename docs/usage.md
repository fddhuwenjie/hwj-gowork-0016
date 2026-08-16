# 使用示例（curl）

以下示例假设服务运行在 `http://localhost:8080`。

## 1. 登记染缸

```bash
curl -X POST http://localhost:8080/api/dyebaths \
  -H 'Content-Type: application/json' \
  -d '{"id":"D001","name":"一号染缸"}'
```

## 2. 登记色批

```bash
curl -X POST http://localhost:8080/api/batches \
  -H 'Content-Type: application/json' \
  -d '{"id":"B001","dyebath_id":"D001"}'
```

## 3. 添加测量

```bash
curl -X POST http://localhost:8080/api/batches/B001/measurements \
  -H 'Content-Type: application/json' \
  -d '{"id":"M1","standard_value":100,"measured_value":104.5,"tolerance":5}'
```

## 4. 完成测量

```bash
curl -X POST http://localhost:8080/api/batches/B001/complete-measuring
```

## 5. 提交复核

```bash
curl -X POST http://localhost:8080/api/batches/B001/submit-review
```

## 6. 查询待复核批次

```bash
curl http://localhost:8080/api/batches/pending-review
```

## 7. 批准放行（不超差时）

```bash
curl -X POST http://localhost:8080/api/batches/B001/approve
```

若超差，会返回 422 错误。

## 8. 退回返工

```bash
curl -X POST http://localhost:8080/api/batches/B001/rework
```

退回后可继续添加新测量（新轮次）。
