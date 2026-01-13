# Short URL - 短链接服务

基于 go-zero 框架实现的短链接服务，支持将长链接压缩成 6-8 位的短字符串，并提供自动重定向功能。

## 功能特性

- 基于 go-zero 微服务框架
- 将长链接转换为 6-8 位短码
- 使用 MySQL 持久化存储
- RESTful API 接口
- 自动重定向到原始链接
- 幂等性保证（相同 URL 返回相同短码）
- 哈希冲突处理（使用时间戳和随机数）
- 并发安全（利用数据库唯一约束）

## API 使用

### 创建短链接

```bash
curl -X POST http://localhost:8089/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://www.google.com"}'
```

响应：

```json
{
  "errorCode": 0,
  "errorMessage": "",
  "succeed": true,
  "data": {
    "short_url": "http://localhost:8089/j3vvey",
    "short_code": "j3vvey",
    "long_url": "https://www.google.com"
  }
}
```

### 访问短链接

```bash
curl -L http://localhost:8089/j3vvey
```

会自动重定向（HTTP 302）到原始链接。

## 工作原理

### 1. 短码生成
- 对长 URL 进行 MD5 哈希
- 将哈希值转换为 Base64 编码
- 提取前 6-8 位字母数字字符作为短码

### 2. 存储映射
- 短码和长 URL 的映射关系存储在 MySQL 中
- 使用唯一索引保证短码不重复

### 3. 重定向
- 用户访问 `/{shortCode}`
- 从存储中查找对应的长 URL
- 返回 HTTP 302 重定向

### 4. 冲突处理
- 如果短码已存在且对应不同的 URL
- 使用时间戳和随机数重新生成短码（不修改原始 URL）
- 利用数据库唯一约束处理并发冲突
- 最多重试 100 次

### 5. 并发安全
- 使用数据库的 UNIQUE 约束检测冲突
- 插入失败时自动重试生成新短码


## 性能优化建议

1. **数据库优化**：
   - 调整连接池参数（已设置为最大 100 个连接）
   - 考虑使用 Redis 作为缓存层

2. **水平扩展**：
   - go-zero 支持服务注册与发现
   - 可以部署多个实例，通过负载均衡分发请求

## 注意事项
- 短码长度默认为 6 位，可在配置文件中调整
- 相同的 URL 会返回相同的短码（幂等性）
- 短码冲突时会自动重试，不会修改原始 URL
- 并发场景下使用数据库唯一约束保证数据一致性

## 优化建议
1. 添加 Redis 缓存层
2. 添加短链接过期时间
3. 添加 API 限流
